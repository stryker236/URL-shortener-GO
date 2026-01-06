package handler

import (
	"encoding/json"
	"net/http"
	"url_shortener/internal/service"
)

type ShortenHandler struct {
	service *service.URLService
}

func NewShortenHandler(s *service.URLService) *ShortenHandler {
	return &ShortenHandler{service: s}
}

type shortenRequest struct {
	URL string `json:"url"`
}

type shortenResponse struct {
	Code string `json:"code"`
}

// POST /shorten
func (h *ShortenHandler) Handle(w http.ResponseWriter, r *http.Request) {
	var req shortenRequest
	err := json.NewDecoder(r.Body).Decode(&req) // TODO: mudar para marshalJSON
	if err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	url, err := h.service.CreateShortURL(req.URL)
	if err != nil {
		http.Error(w, "failed to create short URL", http.StatusInternalServerError)
		return
	}

	resp := shortenResponse{Code: url.Code}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
