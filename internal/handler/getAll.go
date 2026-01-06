package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"url_shortener/internal/service"
)

type GetAllHandler struct {
	service *service.URLService
}

func NewGetAllHandler(s *service.URLService) *GetAllHandler {
	return &GetAllHandler{service: s}
}

// GET /all
func (h *GetAllHandler) Handle(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Handling request to get all URLs")
	urls, err := h.service.GetAllURLs()
	if err != nil {
		http.Error(w, "failed to get URLs", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(urls)
}
