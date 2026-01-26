package repositories

import (
	"alpha-stock/models"

	"gorm.io/gorm"
)

type StockRepository interface {
	GetStocks(keyword string) ([]models.Stock, error)
	GetBestStocks() ([]models.Stock, error)
}

type stockRepository struct {
	db *gorm.DB
}

func NewStockRepository(db *gorm.DB) StockRepository {
	return &stockRepository{db: db}
}

func (r *stockRepository) GetStocks(keyword string) ([]models.Stock, error) {
	var stocks []models.Stock
	query := r.db

	if keyword != "" {
		searchTerm := "%" + keyword + "%"
		query = query.Where("ticker ILIKE ? OR company ILIKE ?", searchTerm, searchTerm)
	}

	if err := query.Order("time desc").Find(&stocks).Error; err != nil {
		return nil, err
	}
	return stocks, nil
}

func (r *stockRepository) GetBestStocks() ([]models.Stock, error) {
	var stocks []models.Stock
	if err := r.db.Where("action = ?", "target raised by").Limit(20).Find(&stocks).Error; err != nil {
		return nil, err
	}
	return stocks, nil
}
