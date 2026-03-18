package model

import "time"

type Article struct {
	ArticleID       string    `json:"article_id"`
	UserID          string    `json:"user_id"`
	CategoryID      string    `json:"category_id"`
	Title           string    `json:"title"`
	Slug            string    `json:"slug"`
	Content         string    `json:"content,omitempty"`
	AISummary       *string   `json:"ai_summary,omitempty"`
	Locale          string    `json:"locale"`
	Country         *string   `json:"country,omitempty"`
	City            *string   `json:"city,omitempty"`
	Status          string    `json:"status"`
	PlagiarismScore *float64  `json:"plagiarism_score,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type ArticleRating struct {
	RatingID  string    `json:"rating_id"`
	ArticleID string    `json:"article_id"`
	RaterID   string    `json:"rater_id"`
	Score     float64   `json:"score"`
	CreatedAt time.Time `json:"created_at"`
}

type ArticleReport struct {
	ReportID   string    `json:"report_id"`
	ArticleID  string    `json:"article_id"`
	ReporterID string    `json:"reporter_id"`
	Reason     string    `json:"reason"`
	Notes      *string   `json:"notes,omitempty"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}