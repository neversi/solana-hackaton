package postgresql

import "errors"

var (
	// ErrSubscriptionNotFound ошибка, когда подписка не найдена
	ErrSubscriptionNotFound = errors.New("subscription not found")
	// ErrPaymentNotFound ошибка, когда платеж не найден
	ErrPaymentNotFound = errors.New("payment not found")
	// ErrPlanNotFound ошибка, когда план подписки не найден
	ErrPlanNotFound = errors.New("subscription plan not found")
)
