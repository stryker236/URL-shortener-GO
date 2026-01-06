package main

import (
	"log"
	"net/http"
	"url_shortener/internal/config"
	"url_shortener/internal/handler"
	"url_shortener/internal/model"
	"url_shortener/internal/repo"
	"url_shortener/internal/service"

	"github.com/go-chi/chi/v5"
)

func main() {
	db := config.ConnectDB()
	db.AutoMigrate(&model.URL{})

	urlRepo := repo.NewURLRepo(db)
	urlService := service.NewURLService(urlRepo)
	URLHandler := handler.NewURLHandler(urlService)

	r := chi.NewRouter()

	r.Post("/shorten", URLHandler.Create)
	r.Get("/all", URLHandler.GetAll)
	r.Get("/{code}", URLHandler.Redirect)

	log.Println("API rodando em :8080")
	http.ListenAndServe(":8080", r)
}
