package url_mapping

import "time"

type URLMapping struct {
	ID          int64      `db:"id" json:"id"`
	UserID      int64      `db:"user_id" json:"user_id"`
	ShortCode   string     `db:"short_code" json:"short_code"`
	OriginalURL string     `db:"original_url" json:"original_url"`
	Active      bool       `db:"active" json:"active"`
	ClickCount  int64      `db:"click_count" json:"click_count"`
	CreatedAt   time.Time  `db:"created_at" json:"created_at"`
	ExpiresAt   *time.Time `db:"expires_at" json:"expires_at,omitempty"`
	UpdatedAt   *time.Time `db:"updated_at" json:"updated_at,omitempty"`
	DeletedAt   *time.Time `db:"deleted_at" json:"deleted_at,omitempty"`
}

type CreateShortURLRequest struct {
	OriginalURL string `json:"original_url" binding:"required,url"`
}

type CreateShortURLResponse struct {
	ShortCode   string `json:"short_code"`
	OriginalURL string `json:"original_url"`
}

type RedirectShortURLRequest struct {
	ShortCode     string        `json:"short_code" binding:"required"`
	AnalyticsData AnalyticsData `json:"analytics_data"`
}

type RedirectShortURLResponse struct {
	OriginalURL string `json:"original_url"`
}

type AnalyticsData struct {
	IPAddress  string    `json:"ip_address"`
	UserAgent  string    `json:"user_agent"`
	Referrer   string    `json:"referrer"`
	AccessedAt time.Time `json:"accessed_at"`
}
