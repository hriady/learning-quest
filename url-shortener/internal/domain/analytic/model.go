package analytic

type ClickAnalytic struct {
	ID        int64  `db:"id" json:"id"`
	ShortCode string `db:"short_code" json:"short_code"`
	ClickedAt string `db:"clicked_at" json:"clicked_at"`
	IPAddress string `db:"ip_address" json:"ip_address"`
	UserAgent string `db:"user_agent" json:"user_agent"`
	Referer   string `db:"referer" json:"referer"`
}
