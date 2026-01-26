package controllers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"alpha-stock/models"
)

// MockStockRepository is a mock implementation of repositories.StockRepository
type MockStockRepository struct {
	mock.Mock
}

func (m *MockStockRepository) GetStocks(keyword string) ([]models.Stock, error) {
	args := m.Called(keyword)
	return args.Get(0).([]models.Stock), args.Error(1)
}

func (m *MockStockRepository) GetBestStocks() ([]models.Stock, error) {
	args := m.Called()
	return args.Get(0).([]models.Stock), args.Error(1)
}

func TestGetStocks_Success(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	mockRepo := new(MockStockRepository)
	controller := NewStockController(mockRepo)

	expectedStocks := []models.Stock{
		{Ticker: "AAPL", Company: "Apple Inc."},
		{Ticker: "GOOGL", Company: "Alphabet Inc."},
	}

	mockRepo.On("GetStocks", "").Return(expectedStocks, nil)

	r := gin.Default()
	r.GET("/stocks", controller.GetStocks)

	// Execute
	req, _ := http.NewRequest("GET", "/stocks", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "AAPL")
	assert.Contains(t, w.Body.String(), "GOOGL")
	mockRepo.AssertExpectations(t)
}

func TestGetStocks_WithKeyword_Success(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	mockRepo := new(MockStockRepository)
	controller := NewStockController(mockRepo)

	expectedStocks := []models.Stock{
		{Ticker: "AAPL", Company: "Apple Inc."},
	}

	mockRepo.On("GetStocks", "Apple").Return(expectedStocks, nil)

	r := gin.Default()
	r.GET("/stocks", controller.GetStocks)

	// Execute
	req, _ := http.NewRequest("GET", "/stocks?keyword=Apple", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Apple Inc.")
	mockRepo.AssertExpectations(t)
}

func TestGetStocks_Error(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	mockRepo := new(MockStockRepository)
	controller := NewStockController(mockRepo)

	mockRepo.On("GetStocks", "").Return([]models.Stock{}, errors.New("database error"))

	r := gin.Default()
	r.GET("/stocks", controller.GetStocks)

	// Execute
	req, _ := http.NewRequest("GET", "/stocks", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "Failed to fetch stocks")
	mockRepo.AssertExpectations(t)
}

func TestGetBestStocks_Success(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	mockRepo := new(MockStockRepository)
	controller := NewStockController(mockRepo)

	expectedStocks := []models.Stock{
		{Ticker: "MSFT", Company: "Microsoft", Action: "target raised by"},
	}

	mockRepo.On("GetBestStocks").Return(expectedStocks, nil)

	r := gin.Default()
	r.GET("/stocks/best", controller.GetBestStocks)

	// Execute
	req, _ := http.NewRequest("GET", "/stocks/best", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "MSFT")
	mockRepo.AssertExpectations(t)
}

func TestGetBestStocks_Error(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	mockRepo := new(MockStockRepository)
	controller := NewStockController(mockRepo)

	mockRepo.On("GetBestStocks").Return([]models.Stock{}, errors.New("database error"))

	r := gin.Default()
	r.GET("/stocks/best", controller.GetBestStocks)

	// Execute
	req, _ := http.NewRequest("GET", "/stocks/best", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "Failed to fetch target raised stocks")
	mockRepo.AssertExpectations(t)
}
