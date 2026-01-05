package handlers

import (
	"encoding/json"
	"net/http"
	"sexto_projeto/models"
)

func Health(w http.ResponseWriter, r *http.Request) {
	response := models.HealthResponse{
		Status:  "ok",
		Version: "1.0.0",
		Uptime:  "online",
		Service: "API",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
