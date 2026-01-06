package repo

import (
	"fmt"
	"gorm.io/gorm"
	"url_shortener/internal/model"
)

type URLRepo struct {
	db *gorm.DB
}

// Constructor
func NewURLRepo(db *gorm.DB) *URLRepo {
	return &URLRepo{db: db}
}

// Salva uma URL no banco
func (r *URLRepo) SaveURL(url *model.URL) error {
	return r.db.Save(url).Error
}

// Busca uma URL pelo código curto
func (r *URLRepo) FindByCode(code string) (*model.URL, error) {
	var url model.URL
	err := r.db.Raw("SELECT * FROM urls WHERE code = ?", code).Scan(&url).Error
	if err != nil {
		return nil, err
	}
	return &url, nil
}

func (r *URLRepo) FindAll() ([]*model.URL, error) {
	fmt.Println("Fetching all URLs from the database")
	var urls []*model.URL
	err := r.db.Raw("SELECT * FROM urls").Scan(&urls).Error
	if err != nil {
		return nil, err
	}
	return urls, nil
}
