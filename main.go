package main

import (
	"log"
	"net/http"
	"url_shortener/internal/config"
	"url_shortener/internal/handler"
	"url_shortener/internal/model"
	"url_shortener/internal/repo"
	"url_shortener/internal/service"

	"github.com/gorilla/mux"
)

func main() {
	db := config.ConnectDB()
	db.AutoMigrate(&model.URL{})

	urlRepo := repo.NewURLRepo(db)
	urlService := service.NewURLService(urlRepo)

	shortenHandler := handler.NewShortenHandler(urlService)
	redirectHandler := handler.NewRedirectHandler(urlService)
	getAllHandler := handler.NewGetAllHandler(urlService)

	r := mux.NewRouter()
	r.HandleFunc("/shorten", shortenHandler.Handle).Methods("POST")
	r.HandleFunc("/all", getAllHandler.Handle).Methods("GET")
	r.HandleFunc("/{code}", redirectHandler.Handle).Methods("GET")

	log.Println("API rodando em :8080")
	http.ListenAndServe(":8080", r)
}
