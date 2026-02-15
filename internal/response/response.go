package response

import (
	"encoding/json"
	"net/http"
)

func Success(w http.ResponseWriter, payload interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(payload)
}

func Error(w http.ResponseWriter, message string, statusCode int) {
	Success(w, map[string]string{
		"error": message,
	}, statusCode)
}
