package routes

import (
	"alpha-stock/controllers"
	"alpha-stock/db"
	"alpha-stock/repositories"

	"github.com/gin-gonic/gin"
)

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT")
	}
}

func SetupRouter() *gin.Engine {
	r := gin.Default()
	r.Use(CORSMiddleware())

	// Initialize dependencies
	stockRepo := repositories.NewStockRepository(db.DB)
	stockController := controllers.NewStockController(stockRepo)

	r.GET("/stocks", stockController.GetStocks)
	r.GET("/stocks/best", stockController.GetBestStocks)

	return r
}
