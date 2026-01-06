package handler

import (
	"github.com/gorilla/mux"
	"net/http"
	"url_shortener/internal/service"
	"fmt"
)

type RedirectHandler struct {
	service *service.URLService
}

func NewRedirectHandler(s *service.URLService) *RedirectHandler {
	return &RedirectHandler{service: s}
}

// GET /{code}
func (h *RedirectHandler) Handle(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	code := vars["code"]

	original, err := h.service.ResolveCode(code)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	fmt.Printf("Redirecting code %s to URL %s\n", code, original)
	w.Write([]byte(fmt.Sprintf("URL original: %s", original)))
	// http.Redirect(w, r, original, http.StatusFound) // TODO: Ainda nao temos página para haver rediretionamento
}
