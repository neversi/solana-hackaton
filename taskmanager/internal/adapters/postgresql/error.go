package postgresql

import "errors"

var (
	// ErrTaskNotFound ошибка, когда задача не найдена
	ErrTaskNotFound = errors.New("task not found")
)
