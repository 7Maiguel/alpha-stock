package controllers

import (
	"alpha-stock/db"
	"alpha-stock/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetStocks(c *gin.Context) {
	keyword := c.Query("keyword")
	var stocks []models.Stock

	query := db.DB

	if keyword != "" {
		searchTerm := "%" + keyword + "%"
		query = query.Where("ticker ILIKE ? OR company ILIKE ?", searchTerm, searchTerm)
	}

	if err := query.Order("time desc").Find(&stocks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch stocks"})
		return
	}
	c.JSON(http.StatusOK, stocks)
}

func GetBestStocks(c *gin.Context) {
	var stocks []models.Stock

	if err := db.DB.Where("action = ?", "target raised by").Find(&stocks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch target raised stocks"})
		return
	}

	c.JSON(http.StatusOK, stocks)
}
