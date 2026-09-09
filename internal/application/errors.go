package application

import "errors"

var (
	// не найдено
	ErrNotFound = errors.New("not found")
	// валидация
	ErrValidation = errors.New("validation failed")
	// конфликт
	ErrConflict = errors.New("conflict")
)
