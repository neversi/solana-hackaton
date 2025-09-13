package redis

import "errors"

var (
	// ErrNotFound возвращается когда запрашиваемый контракт не найден
	ErrNotFound = errors.New("contract not found")
)
