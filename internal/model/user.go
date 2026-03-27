package model

import "time"

type User struct {
	UserID     string    `json:"user_id"`
	Name       string    `json:"name"`
	Email      string    `json:"email"`
	// PasswordHash string `json:"-"`
	ProfileURL *string   `json:"profile_url,omitempty"`
	Role       string    `json:"role"`
	Locale     string    `json:"locale"`
	IsVerified bool      `json:"is_verified"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Session struct {
	SessionID  string    `json:"session_id"`
	UserID     string    `json:"user_id"`
	TokenHash  string    `json:"-"`
	ClientType string    `json:"client_type"`
	IPAddress  *string   `json:"ip_address,omitempty"`
	UserAgent  *string   `json:"user_agent,omitempty"`
	ExpiresAt  time.Time `json:"expires_at"`
	CreatedAt  time.Time `json:"created_at"`
}

type Writer struct {
	UserID   string    `json:"user_id"`
	Bio      *string   `json:"bio,omitempty"`
	Country  *string   `json:"country,omitempty"`
	City     *string   `json:"city,omitempty"`
	JoinedAt time.Time `json:"joined_at"`
}

type WriterScore struct {
	UserID           string    `json:"user_id"`
	AvgRating        float64   `json:"avg_rating"`
	ArticleCount     int       `json:"article_count"`
	ReadCount        int       `json:"read_count"`
	ActivityScore    float64   `json:"activity_score"`
	CompositeScore   float64   `json:"composite_score"`
	LastCalculatedAt time.Time `json:"last_calculated_at"`
}

type Competition struct {
	CompetitionID string    `json:"competition_id"`
	Topic         string    `json:"topic"`
	Description   *string   `json:"description,omitempty"`
	CategoryID    *string   `json:"category_id,omitempty"`
	StartAt       time.Time `json:"start_at"`
	EndAt         time.Time `json:"end_at"`
	Status        string    `json:"status"`
	WinnerID      *string   `json:"winner_id,omitempty"`
	PointReward   int       `json:"point_reward"`
	CreatedAt     time.Time `json:"created_at"`
}

type OrganizationJob struct {
	JobID          string    `json:"job_id"`
	OrganizationID string    `json:"organization_id"`
	Title          string    `json:"title"`
	Category       string    `json:"category"`
	MinArticles    int       `json:"min_articles"`
	MinScore       float64   `json:"min_score"`
	IsOpen         bool      `json:"is_open"`
	CreatedAt      time.Time `json:"created_at"`
}

type I18nString struct {
	Key    string `json:"key"`
	Locale string `json:"locale"`
	Value  string `json:"value"`
}
