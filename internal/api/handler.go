package api

import (
	"encoding/json"
	"net/http"
	"url-shortener/internal/models"
	"url-shortener/internal/services"
)

func shortenUrl(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}

	var req models.ShortenRequest
	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
	}

	shorten, err := services.ShortenUrl(req)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusInternalServerError)
	}

	resp := models.ShortenResponse{
		Shorten: shorten,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)

}

func redirectUrl(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}

	code := r.PathValue("code")
	if code == "" {
		http.Error(w, "Cannot find any code", http.StatusBadRequest)
		return
	}

	original, err := services.GetOriginalUrl(code)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusNotFound)
	}

	http.Redirect(w, r, original, http.StatusFound)
}
