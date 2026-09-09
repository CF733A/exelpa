package http

import (
	"errors"
	"log"
	"net/http"

	"exelpa-v2/internal/application"
)

// writeServiceError переводит ошибку application-слоя в JSON-ответ с
// подходящим HTTP-статусом; общий паттерн для всех /api/*-эндпоинтов
func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, application.ErrValidation):
		writeJSONError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, application.ErrNotFound):
		writeJSONError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, application.ErrConflict):
		writeJSONError(w, http.StatusConflict, err.Error())
	default:
		log.Printf("http: unexpected error: %v", err)
		writeJSONError(w, http.StatusInternalServerError, "internal error")
	}
}
