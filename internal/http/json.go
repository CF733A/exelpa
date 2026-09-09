package http

import (
	"encoding/json"
	"log"
	"net/http"
)

// writeJSON пишет успешный JSON-ответ
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("http: write json response: %v", err)
	}
}

// writeJSONError пишет ошибку в едином формате {"error": "message"}
func writeJSONError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
