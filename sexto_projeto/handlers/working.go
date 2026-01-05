package handlers

import (
	"encoding/json"
	"net/http"
	"sexto_projeto/models"
)

func Working(w http.ResponseWriter, r *http.Request) {
	response := models.WorkingResponse{
		Status:  "the application is currently working",
		Version: "1.0.0",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
