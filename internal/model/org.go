package model

import "time"

type SubscriptionPlan struct {
	SubscriptionID string    `json:"subscription_id"`
	Name           string    `json:"name"`
	Amount         float64   `json:"amount"`
	Discount       float64   `json:"discount"`
	DurationDays   int       `json:"duration_days"`
	Perks          []string  `json:"perks"`
	CreatedAt      time.Time `json:"created_at"`
}
