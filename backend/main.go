package main

import (
	"mole-stock/db"
	"mole-stock/models"
	"mole-stock/routes"
	"mole-stock/services"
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
