package models

import (
	"time"
)

type Stock struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	Ticker     string    `json:"ticker" gorm:"uniqueIndex"`
	Company    string    `json:"company" gorm:"index"`
	Brokerage  string    `json:"brokerage"`
	Action     string    `json:"action"`
	RatingFrom string    `json:"rating_from"`
	RatingTo   string    `json:"rating_to"`
	TargetFrom float64   `json:"target_from"`
	TargetTo   float64   `json:"target_to"`
	Time       time.Time `json:"time"`
}
