package response

import (
	"encoding/json"
	"net/http"
)

// Response standar untuk semua API
type JSONResponse struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// SendSuccess mengirimkan response HTTP sukses secara seragam
func SendSuccess(w http.ResponseWriter, statusCode int, message string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(JSONResponse{
		Status:  statusCode,
		Message: message,
		Data:    data,
	})
}

// SendError mengirimkan response HTTP error secara seragam
func SendError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(JSONResponse{
		Status:  statusCode,
		Message: message,
	})
}
