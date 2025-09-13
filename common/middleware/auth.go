package middleware

import "context"

// userAuthInfoKey - приватный тип, чтобы избежать коллизий ключей в контексте.
type userAuthInfoKey struct{}

// TODO: Добавить инфу о том, премиум ли юзер
// UserAuthInfo содержит информацию об аутентифицированном пользователе.
type UserAuthInfo struct {
	UserID     int64
	Username   string
	AuthSource string
}

// NewContextWithAuthInfo добавляет UserAuthInfo в контекст.
func NewContextWithAuthInfo(ctx context.Context, info UserAuthInfo) context.Context {
	return context.WithValue(ctx, userAuthInfoKey{}, info)
}

// FromContext извлекает UserAuthInfo из контекста.
// Возвращает UserAuthInfo и true, если информация найдена, иначе пустую структуру и false.
func FromContext(ctx context.Context) (UserAuthInfo, bool) {
	info, ok := ctx.Value(userAuthInfoKey{}).(UserAuthInfo)
	return info, ok
}
