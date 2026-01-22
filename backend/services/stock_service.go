package services

import (
	"alpha-stock/db"
	"alpha-stock/models"
	"alpha-stock/utils"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

type StockResponse struct {
	Ticker     string    `json:"ticker"`
	Company    string    `json:"company"`
	Brokerage  string    `json:"brokerage"`
	Action     string    `json:"action"`
	RatingFrom string    `json:"rating_from"`
	RatingTo   string    `json:"rating_to"`
	TargetFrom string    `json:"target_from"`
	TargetTo   string    `json:"target_to"`
	Time       time.Time `json:"time"`
}

type StockListResponse struct {
	Items []StockResponse `json:"items"`
}

func SyncStocks() {
	fmt.Println("Starting stock sync...")
	apiURL := os.Getenv("STOCKS_API_URL")
	apiKey := os.Getenv("STOCKS_API_KEY")

	if apiURL == "" || apiKey == "" {
		fmt.Println("Error: STOCKS_API_URL or STOCKS_API_KEY not set")
		return
	}

	client := &http.Client{}
	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		fmt.Printf("Error creating request: %v\n", err)
		return
	}

	req.Header.Add("Authorization", "Bearer "+apiKey)

	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Error making request: %v\n", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("Error: Received status code %d\n", resp.StatusCode)
		return
	}

	var apiResponse StockListResponse

	if err := json.NewDecoder(resp.Body).Decode(&apiResponse); err != nil {
		fmt.Printf("Error decoding response: %v\n", err)
		return
	}

	stockResponses := apiResponse.Items

	fmt.Printf("Fetched %d stocks", len(stockResponses))

	for _, s := range stockResponses {
		var existingStock models.Stock
		result := db.DB.Where("ticker = ?", s.Ticker).First(&existingStock)

		// Parse float values once
		targetFrom := utils.ParseFloat(s.TargetFrom)
		targetTo := utils.ParseFloat(s.TargetTo)

		if result.Error != nil && result.Error.Error() != "record not found" {
			// Record not found (or other error), create new
			stock := models.Stock{
				Ticker:     s.Ticker,
				Company:    s.Company,
				Brokerage:  s.Brokerage,
				Action:     s.Action,
				RatingFrom: s.RatingFrom,
				RatingTo:   s.RatingTo,
				TargetFrom: targetFrom,
				TargetTo:   targetTo,
				Time:       s.Time,
			}

			if err := db.DB.Create(&stock).Error; err != nil {
				fmt.Printf("Error saving stock %s: %v\n", stock.Ticker, err)
			}
		} else {
			// Record found, check if new data is more recent
			// Truncate to microsecond to handle DB precision loss
			if s.Time.Truncate(time.Microsecond).After(existingStock.Time.Truncate(time.Microsecond)) {
				existingStock.Company = s.Company
				existingStock.Brokerage = s.Brokerage
				existingStock.Action = s.Action
				existingStock.RatingFrom = s.RatingFrom
				existingStock.RatingTo = s.RatingTo
				existingStock.TargetFrom = targetFrom
				existingStock.TargetTo = targetTo
				existingStock.Time = s.Time

				if err := db.DB.Save(&existingStock).Error; err != nil {
					fmt.Printf("Error updating stock %s: %v\n", existingStock.Ticker, err)
				} else {
					fmt.Printf("Updated stock %s\n", existingStock.Ticker)
				}
			}
		}
	}
	fmt.Println("Stock sync completed.")
}
