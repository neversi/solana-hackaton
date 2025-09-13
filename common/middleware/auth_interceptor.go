package middleware

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"fmt"
	"log"
	"strings"

	authjwt "github.com/neversi/solana-hackaton/authservice/pkg/auth"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// AuthInterceptorConfig содержит конфигурацию для AuthInterceptor
type AuthInterceptorConfig struct {
	PublicKeyPEMBase64 string // Публичный ключ для проверки JWT, в Base64
	BotAPIKey          string // API ключ для аутентификации бота
}

type AuthInterceptor struct {
	logger    scratchLogger.Logger
	publicKey *rsa.PublicKey
	botAPIKey string
}

func NewAuthInterceptor(logger scratchLogger.Logger, cfg AuthInterceptorConfig) (*AuthInterceptor, error) {
	if cfg.PublicKeyPEMBase64 == "" {
		log.Println("Предупреждение: Публичный ключ JWT (PublicKeyPEMBase64) не сконфигурирован. JWT аутентификация будет недоступна.")
	}
	if cfg.BotAPIKey == "" {
		log.Println("Предупреждение: API ключ бота (BotAPIKey) не сконфигурирован. Аутентификация бота по ключу будет недоступна.")
	}

	var rsaPublicKey *rsa.PublicKey

	if cfg.PublicKeyPEMBase64 != "" {
		publicKeyBytes, err := base64.StdEncoding.DecodeString(cfg.PublicKeyPEMBase64)
		if err != nil {
			return nil, fmt.Errorf("не удалось декодировать публичный ключ JWT из Base64: %w", err)
		}
		rsaPublicKey, err = jwt.ParseRSAPublicKeyFromPEM(publicKeyBytes)
		if err != nil {
			return nil, fmt.Errorf("не удалось распарсить публичный ключ JWT RSA из PEM: %w", err)
		}

		log.Println("Публичный ключ JWT успешно загружен и распарсен.")
	}

	return &AuthInterceptor{
		logger:    logger,
		publicKey: rsaPublicKey,
		botAPIKey: cfg.BotAPIKey,
	}, nil
}

// UnaryServerInterceptor возвращает UnaryServerInterceptor для проверки аутентификации
func (ai *AuthInterceptor) UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		ai.logger.Debug(ctx, "AuthInterceptor: обрабатывается вызов", "вызов", info.FullMethod)

		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			ai.logger.Debug(ctx, "AuthInterceptor: метаданные отсутствуют. Запрос может быть отклонен хендлером, если требуется аутентификация.")
			// Пропускаем дальше, RPC хендлер должен решить, можно ли без аутентификации
			return handler(ctx, req)
		}

		ai.logger.Debug(ctx, "AuthInterceptor: Входящие метаданные", "metadata", md)

		// 1. Попытка аутентификации по JWT (для Mini App через Gateway)
		authHeaders := md.Get("authorization") // gRPC-Gateway передает HTTP заголовок 'Authorization' сюда
		if len(authHeaders) > 0 {
			authHeader := authHeaders[0]
			if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
				tokenString := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))

				if tokenString == "" {
					ai.logger.Debug(ctx, "AuthInterceptor: Пустой Bearer токен.")

					return nil, status.Errorf(codes.Unauthenticated, "токен JWT отсутствует после Bearer")
				}
				if ai.publicKey == nil {
					ai.logger.Debug(ctx, "AuthInterceptor: Публичный ключ JWT не загружен, невозможно проверить токен.")

					return nil, status.Errorf(codes.Internal, "ошибка конфигурации сервера: публичный ключ JWT отсутствует")
				}

				claims := &authjwt.Claims{}
				token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
					if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
						return nil, fmt.Errorf("неожиданный метод подписи JWT: %v", token.Header["alg"])
					}

					return ai.publicKey, nil
				})

				if err == nil && token.Valid {
					ai.logger.Debug(ctx, "AuthInterceptor: JWT токен валиден для", "userID", claims.UserID)

					authInfo := UserAuthInfo{
						UserID:     claims.UserID,
						Username:   claims.Username,
						AuthSource: "jwt",
					}
					newCtx := NewContextWithAuthInfo(ctx, authInfo)
					return handler(newCtx, req)
				}
				// Если токен предоставлен, но невалиден - это однозначно ошибка для клиента, который его прислал.
				ai.logger.Debug(ctx, "AuthInterceptor: Предоставленный JWT токен невалиден", "err", err)
				return nil, status.Errorf(codes.Unauthenticated, "предоставленный JWT токен невалиден или истек")
			}
			// Если есть заголовок Authorization, но он не Bearer, и мы ожидаем Bearer от MiniApp
			ai.logger.Debug(ctx, "AuthInterceptor: Заголовок Authorization не является Bearer токеном.", "authHeader", authHeader)
			return nil, status.Errorf(codes.Unauthenticated, "неверный формат заголовка Authorization, ожидается Bearer")
		}

		// 2. Попытка аутентификации по API ключу бота (для прямых gRPC вызовов от бота)
		// Проверяем только если не было заголовка "authorization" или он был не Bearer (и мы решили это пропустить)
		if ai.botAPIKey != "" { // Если Bot API Key вообще сконфигурирован
			apiKeyHeaders := md.Get("x-internal-api-key") // Заголовок для ключа бота
			if len(apiKeyHeaders) > 0 {
				if apiKeyHeaders[0] == ai.botAPIKey {
					ai.logger.Debug(ctx, "AuthInterceptor: Аутентификация по API ключу бота прошла успешно для метода.", "method", info.FullMethod)

					// Для бота UserID обычно приходит в самом запросе.
					// Можно добавить в контекст информацию, что это бот.
					authInfo := UserAuthInfo{
						// UserID для бота будет извлечен в RPC хендлере из запроса
						AuthSource: "bot_api_key",
					}
					newCtx := NewContextWithAuthInfo(ctx, authInfo)

					return handler(newCtx, req)
				}
				ai.logger.Debug(ctx, "AuthInterceptor: Предоставлен неверный API ключ бота.", "apiKey", apiKeyHeaders[0])
				// Если ключ предоставлен, но неверный - это ошибка
				return nil, status.Errorf(codes.Unauthenticated, "неверный API ключ")
			}
		}

		// Если ни JWT, ни валидный ключ бота не найдены.
		// Interceptor сам по себе не знает, требует ли конкретный RPC метод аутентификации.
		// Он просто обогащает контекст, если аутентификация прошла.
		// Решение о доступе принимает RPC хендлер на основе информации в контексте или ее отсутствия.
		ai.logger.Warn(ctx, "AuthInterceptor: Аутентификация не пройдена (JWT или API ключ бота не найден/невалиден). Запрос передан хендлеру как есть.", "method", info.FullMethod)

		return handler(ctx, req)
	}
}
