package controllers

import (
	"alpha-stock/repositories"
	"net/http"

	"github.com/gin-gonic/gin"
)

type StockController struct {
	Repo repositories.StockRepository
}

func NewStockController(repo repositories.StockRepository) *StockController {
	return &StockController{Repo: repo}
}

func (sc *StockController) GetStocks(c *gin.Context) {
	keyword := c.Query("keyword")

	stocks, err := sc.Repo.GetStocks(keyword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch stocks"})
		return
	}

	c.JSON(http.StatusOK, stocks)
}

func (sc *StockController) GetBestStocks(c *gin.Context) {
	stocks, err := sc.Repo.GetBestStocks()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch target raised stocks"})
		return
	}

	c.JSON(http.StatusOK, stocks)
}
