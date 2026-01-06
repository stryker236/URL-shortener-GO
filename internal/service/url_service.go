package service

import (
	"errors"
	"fmt"
	"math/rand"
	"time"
	"url_shortener/internal/model"
	"url_shortener/internal/repo"
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
const codeLength = 8

type URLService struct {
	repo *repo.URLRepo
}

// Constructor
func NewURLService(r *repo.URLRepo) *URLService {
	// Inicializa semente do rand
	rand.Seed(time.Now().UnixNano())
	return &URLService{repo: r}
}

// Gera um código aleatório
func generateCode() string {
	b := make([]byte, codeLength)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

// Cria uma short URL e salva no banco
func (s *URLService) CreateShortURL(original string) (*model.URL, error) {
	// Gera código único (pode repetir, simplificado)
	code := generateCode()

	url := &model.URL{
		Code:        code,
		OriginalURL: original,
		CreatedAt:   time.Now(),
		Clicks:      0,
	}

	err := s.repo.SaveURL(url)
	if err != nil {
		return nil, err
	}
	return url, nil
}

// Busca URL original pelo código
func (s *URLService) ResolveCode(code string) (string, error) {
	url, err := s.repo.FindByCode(code)
	if err != nil {
		return "", errors.New("URL não encontrada")
	}
	// Incrementa clicks (simplificado)
	fmt.Println("clicks antes", url.Clicks)
	url.Clicks++
	fmt.Println("clicks depois", url.Clicks)
	_ = s.repo.SaveURL(url)
	return url.OriginalURL, nil
}

func (s *URLService) GetAllURLs() ([]*model.URL, error) {
	fmt.Println("Fetching all URLs from the repository")
	return s.repo.FindAll()
}
