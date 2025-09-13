package middleware

import (
	"context"
	"log"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// AuthenticatedRequest содержит информацию, необходимую для авторизации конкретного запроса.
type AuthenticatedRequest interface {
	GetUserId() int64
}

// AuthorizeAndGetEffectiveUserID выполняет проверку аутентификации и авторизации,
// и возвращает ID пользователя, для которого должна быть выполнена операция.
// requestUserID - это ID пользователя, пришедший в самом запросе (например, из пути URL или тела).
// Для запросов от бота это основной ID. Для JWT - это ID из пути, который сверяется с токеном.
// requireAuth - если true, то анонимный доступ запрещен.
func AuthorizeAndGetEffectiveUserID(ctx context.Context, requestUserID int64, requireAuth bool) (int64, error) {
	const fn = "AuthorizeAndGetEffectiveUserID" // Для логирования

	authInfo, authenticated := FromContext(ctx) // Извлекаем инфо из контекста
	var effectiveUserID int64

	if authenticated {
		if authInfo.AuthSource == "jwt" {
			effectiveUserID = authInfo.UserID // UserID из JWT токена

			// Проверка: requestUserID (из пути URL) должен совпадать с UserID из токена.
			// requestUserID == 0 означает, что ID не был частью пути
			// Если requestUserID != 0, он должен совпадать.
			if requestUserID != 0 && requestUserID != effectiveUserID {
				log.Printf("%s: Отказ в доступе. UserID в запросе (%d) не совпадает с UserID из JWT (%d)", fn, requestUserID, effectiveUserID)
				return 0, status.Errorf(codes.PermissionDenied, "%s: доступ запрещен, UserID запроса (%d) не соответствует токену (%d)", fn, requestUserID, effectiveUserID)
			}
		} else if authInfo.AuthSource == "bot_api_key" {
			// Запрос от доверенного бота. requestUserID - это ID из тела gRPC запроса от бота.
			if requestUserID == 0 {
				log.Printf("%s: Отказ в доступе. UserID не указан в запросе от аутентифицированного бота.", fn)
				return 0, status.Errorf(codes.InvalidArgument, "%s: user_id обязателен в запросе от бота", fn)
			}
			effectiveUserID = requestUserID
		} else {
			log.Printf("%s: Критическая ошибка. Неизвестный источник аутентификации '%s', хотя запрос помечен как аутентифицированный.", fn, authInfo.AuthSource)
			return 0, status.Errorf(codes.Internal, "%s: внутренняя ошибка конфигурации аутентификации", fn)
		}
	} else {
		// Аутентификация не пройдена (ни JWT, ни API ключ бота).
		if requireAuth {
			log.Printf("%s: Отказ в доступе. Требуется аутентификация, но она не пройдена.", fn)
			return 0, status.Errorf(codes.Unauthenticated, "%s: требуется аутентификация для доступа к этому ресурсу", fn)
		}
		// Если requireAuth == false, значит анонимный доступ разрешен (для этого конкретного RPC).
		// В этом случае effectiveUserID может быть 0 или взят из requestUserID, если он есть (для неавторизованных, но идентифицируемых запросов).
		// Для наших защищенных методов это не актуально.
		log.Printf("%s: Запрос не аутентифицирован и не требовал аутентификации (requireAuth=false). requestUserID: %d", fn, requestUserID)
		effectiveUserID = requestUserID // Или 0, если анонимные запросы не должны иметь ID.
		// Но для наших случаев requireAuth всегда будет true.
	}

	if requireAuth && effectiveUserID == 0 {
		// Дополнительная проверка на случай, если requireAuth=true, но по какой-то причине effectiveUserID остался 0.
		log.Printf("%s: Критическая ошибка. Аутентификация требовалась, но effectiveUserID равен 0.", fn)
		return 0, status.Errorf(codes.Internal, "%s: не удалось определить ID пользователя после аутентификации", fn)
	}

	log.Printf("%s: Авторизация успешна. EffectiveUserID: %d", fn, effectiveUserID)
	return effectiveUserID, nil
}
