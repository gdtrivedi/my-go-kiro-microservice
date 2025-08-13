package handlers

import (
	"encoding/json"
	"net/http"
)

type HealthResponse struct {
	Message string `json:"message"`
	Status  string `json:"status"`
}

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	response := HealthResponse{
		Message: "Service is healthy",
		Status:  "ok",
	}
	json.NewEncoder(w).Encode(response)
}