package main

import (
	"alpha-stock/db"
	"alpha-stock/models"
	"alpha-stock/routes"
	"alpha-stock/services"
)

func main() {
	// Connect to database
	db.ConnectDatabase()

	// Auto Migrate
	db.DB.AutoMigrate(&models.Stock{})

	// Sync Stocks
	services.SyncStocks()

	// Setup Router
	r := routes.SetupRouter()

	// Run
	r.Run()
}
