// Package grpc - пакет с gRPC клиентом
package grpc

import (
	"context"
	"time"

	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"

	"google.golang.org/grpc"
)

// UnaryLoggingInterceptor логирует запросы и ответы.
func UnaryLoggingInterceptor(logger scratchLogger.Logger) grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req interface{},
		reply interface{},
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		start := time.Now()

		logger.Info(ctx, "request:", "method", method, "params", req)

		err := invoker(ctx, method, req, reply, cc, opts...)

		duration := time.Since(start)
		if err != nil {
			logger.Error(ctx, "error:", "method", method, "time", duration, "error", err)
		} else {
			logger.Info(ctx, "response:", "method", method, "time", duration, "reply", reply)
		}

		return err
	}
}
