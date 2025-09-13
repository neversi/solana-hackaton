package app

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/pprof"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"
	"syscall"
	"time"

	"github.com/goccy/go-json"

	sentry_go "github.com/getsentry/sentry-go"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/recovery"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	httpswagger "github.com/swaggo/http-swagger"
	"gitlab.owlidar.com/owl/scratch/pkg/closer"
	"gitlab.owlidar.com/owl/scratch/pkg/healthcheck"
	"gitlab.owlidar.com/owl/scratch/pkg/logger"
	localotel "gitlab.owlidar.com/owl/scratch/pkg/otel"
	"gitlab.owlidar.com/owl/scratch/pkg/sentry"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
	_ "go.uber.org/automaxprocs"
	"go.uber.org/automaxprocs/maxprocs"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
)

var Health = healthcheck.NewHandler()

// ScratchVersion версия приложения
const ScratchVersion = "v0.3.57"

type App struct {
	ctx            context.Context
	cfg            *Config
	log            logger.Logger
	closer         closer.Closer
	optsGRPCServer []grpc.ServerOption
	swagger        []byte
	GRPCMux        *runtime.ServeMux
	Version        AppVersion
}

type Registrar interface {
	Register(ctx context.Context, mux *runtime.ServeMux, register grpc.ServiceRegistrar) error
}

// New creates new app.
func New(
	ctx context.Context,
	log logger.Logger,
	optGRPCServer ...grpc.ServerOption,
) (*App, error) {
	cfg, err := loadConfig()
	if err != nil {
		return nil, err
	}

	// create Sentry
	if errInitProvider := sentry.InitSentryProvider(cfg); errInitProvider != nil {
		return nil, fmt.Errorf("sentry init error: %v", errInitProvider)
	}

	if _, errOSDK := localotel.SetupOTelSDK(ctx, cfg); errOSDK != nil {
		return nil, errOSDK
	}

	version, err := loadAppVersion()
	if err != nil {
		return nil, err
	}

	grpcMux := runtime.NewServeMux()

	return &App{
		ctx:            ctx,
		cfg:            cfg,
		log:            log,
		optsGRPCServer: optGRPCServer,
		GRPCMux:        grpcMux,
		Version:        version,
	}, nil
}

// Run app
func (app *App) Run(
	registrars ...Registrar,
) error {
	defer func() {
		if ok := sentry_go.Flush(2 * time.Second); !ok {
			app.log.Error(app.ctx, "sentry flush")
		}
	}()

	maxprocs.Logger(func(s string, i ...interface{}) {
		app.log.Info(app.ctx, s, i)
	})

	errChan := make(chan error, 1)
	// create gRPC Server
	gRPCServer, err := app.createGRPCServer(registrars)
	if err != nil {
		return err
	}
	app.AddCloser(func(ctx context.Context) error {
		gRPCServer.GracefulStop()
		return nil
	})

	go func() {
		l, errListen := net.Listen("tcp", app.cfg.GrpcPort)
		if errListen != nil {
			errChan <- errListen
			return
		}

		app.log.Info(app.ctx, "starting gRPC server", "port", app.cfg.GrpcPort)

		errChan <- gRPCServer.Serve(l)
	}()

	// create Http Server
	httpSrv, err := app.createHttpServer()
	if err != nil {
		return err
	}
	app.AddCloser(httpSrv.Shutdown)

	go func() {
		app.log.Info(app.ctx, "starting admin HTTP server", "port", app.cfg.AdminPort)

		errChan <- httpSrv.ListenAndServe()
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)

	select {
	case s := <-stop:
		app.log.Info(app.ctx, "stop signal", s.String())
		app.Close(app.ctx)

		return nil
	case err := <-errChan:
		app.Close(app.ctx)

		return err
	}
}

// AddCloser add func close
func (app *App) AddCloser(f func(ctx context.Context) error) {
	app.closer.Add(f)
}

// Close run close funcs
func (app *App) Close(ctx context.Context) {
	if err := app.closer.Close(ctx); err != nil {
		app.log.Error(ctx, "closer: %v", err)
	}
}

func (app *App) createGRPCServer(
	registrars []Registrar,
) (*grpc.Server, error) {
	gRPCServer := grpc.NewServer(app.createGRPCServerOptions()...)

	reflection.Register(gRPCServer)

	for _, r := range registrars {
		if err := r.Register(app.ctx, app.GRPCMux, gRPCServer); err != nil {
			return nil, err
		}
	}

	return gRPCServer, nil
}

func (app *App) createGRPCServerOptions() []grpc.ServerOption {
	// logger options
	opts := []logging.Option{
		// TODO Обсудить что логируем и когда
		logging.WithLogOnEvents(
			logging.StartCall,
			//logging.FinishCall,
		),
		logging.WithFieldsFromContext(func(ctx context.Context) logging.Fields {
			if span := trace.SpanContextFromContext(ctx); span.IsSampled() {
				return logging.Fields{"TraceID", span.TraceID()}
			}

			return nil
		}),
	}

	optsGRPC := []grpc.ServerOption{
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
		grpc.ChainUnaryInterceptor(
			sentry.UnaryServerTracerInterceptor(),
			logging.UnaryServerInterceptor(logger.InterceptorLogger(app.log), opts...),
			recovery.UnaryServerInterceptor(recovery.WithRecoveryHandlerContext(app.grpcPanicRecoveryHandler())),
		),
	}
	optsGRPC = append(optsGRPC, app.optsGRPCServer...)

	return optsGRPC
}

func (app *App) createHttpServer() (*http.Server, error) {
	httpSrv := http.Server{Addr: app.cfg.AdminPort} //nolint:gosec

	httpMux := http.NewServeMux() // муксер для объединения http и grpc gateway

	defer func() {
		httpSrv.Handler = httpMux
	}()

	httpMux.HandleFunc("/debug/pprof/", pprof.Index)
	httpMux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	httpMux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	httpMux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	httpMux.HandleFunc("/debug/pprof/trace", pprof.Trace)

	// Create HTTP handler for Prometheus metrics
	httpMux.Handle("/metrics", promhttp.Handler())

	// Create kubernetes health handler
	httpMux.HandleFunc("/live", Health.LiveEndpoint)
	httpMux.HandleFunc("/ready", Health.ReadyEndpoint)

	// Create version handler
	httpMux.HandleFunc("/version", app.versionHandler)

	swaggerBytes, err := app.getSwagger()
	if err != nil {
		app.log.Error(app.ctx, "open swagger file: %v", err)
		return &httpSrv, nil
	}

	// Register swagger and return it
	httpMux.HandleFunc("/swagger/", httpswagger.Handler(
		httpswagger.URL("/pkg/docs/api.swagger.json"),
	))

	httpMux.HandleFunc("/pkg/docs/api.swagger.json", func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		_, err := writer.Write(swaggerBytes)
		if err != nil {
			app.log.Error(app.ctx, "error writing api.swagger.json", "error", err)
			writer.WriteHeader(500)
		}
	})

	// Регистрируем обработчики из swagger
	if err := app.addGateway(swaggerBytes, httpMux); err != nil {
		return nil, err
	}

	return &httpSrv, nil
}

func (app *App) grpcPanicRecoveryHandler() recovery.RecoveryHandlerFuncContext {
	meter := otel.Meter("scratch")
	panicsTotal, err := meter.Int64Counter(
		"grpc_req_panics_recovered_total",
		metric.WithDescription("Total number of gRPC requests recovered from internal panic."),
	)
	if err != nil {
		return nil
	}

	return func(ctx context.Context, p any) error {
		panicsTotal.Add(ctx, 1)
		stack := debug.Stack()

		app.log.Error(app.ctx, "recovered from panic", "panic", p, "stack", string(stack))

		return status.Errorf(codes.Internal, "recovered from panic %s. panic %s", p, stack)
	}
}

func (app *App) versionHandler(w http.ResponseWriter, req *http.Request) {
	data, err := json.Marshal(app.Version)
	if err != nil {
		app.log.Error(req.Context(), "failed to marshal version json", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	if _, err = w.Write(data); err != nil {
		app.log.Error(req.Context(), "failed to send version", "error", err)
	}
}

// SetSwagger Установка бинарника свагера
func (app *App) SetSwagger(swagger []byte) {
	app.swagger = swagger
}

func (app *App) getSwagger() ([]byte, error) {
	if app.swagger != nil {
		return app.swagger, nil
	}

	return os.ReadFile("./pkg/docs/api.swagger.json")
}

func (app *App) addGateway(swagger []byte, httpMux *http.ServeMux) error {
	if app.GRPCMux == nil {
		return nil
	}

	var openAPIData map[string]any

	if errUnmarshal := json.Unmarshal(swagger, &openAPIData); errUnmarshal != nil {
		return errUnmarshal
	}

	// Добавляем путь для каждого маршрута, определенного в Swagger
	paths, ok := openAPIData["paths"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid swagger format: paths is not a map")
	}

	for route := range paths {
		if strings.HasPrefix(route, "/debug") || strings.HasPrefix(route, "/metrics") ||
			strings.HasPrefix(route, "/live") || strings.HasPrefix(route, "/ready") ||
			strings.HasPrefix(route, "/version") || strings.HasPrefix(route, "/swagger") {
			continue
		}
		httpMux.Handle(route, app.GRPCMux)
	}

	return nil
}
