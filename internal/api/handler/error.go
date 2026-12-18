package handler

import (
	"encoding/json"
	"log"
	"net/http"
)

// errorResponse is the JSON shape of every error the api returns.
type errorResponse struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// writeError sends a JSON error. Like http.Error, it does not stop the
// handler: the caller must return after calling it.
func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	response := errorResponse{Error: errorDetail{Code: code, Message: message}}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("write error response: %v", err)
	}
}
