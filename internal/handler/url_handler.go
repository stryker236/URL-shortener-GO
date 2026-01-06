package handler

import (
	"encoding/json"
	"net/http"
	"fmt"
	"url_shortener/internal/service"

	"github.com/go-chi/chi/v5"
)

type URLHandler struct {
	service *service.URLService
}

func NewURLHandler(s *service.URLService) *URLHandler {
	return &URLHandler{service: s}
}

type shortenRequest struct {
	URL string `json:"url"`
}

type shortenResponse struct {
	Code string `json:"code"`
}

// POST /shorten
func (h *URLHandler) Create(w http.ResponseWriter, r *http.Request) {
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

// GET /{code}
func (h *URLHandler) Redirect(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")

	original, err := h.service.ResolveCode(code)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	fmt.Printf("Redirecting code %s to URL %s\n", code, original)
	w.Write([]byte(fmt.Sprintf("URL original: %s", original)))
}

// GET /all
func (h *URLHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Handling request to get all URLs")
	urls, err := h.service.GetAllURLs()
	if err != nil {
		http.Error(w, "failed to get URLs", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(urls)
}