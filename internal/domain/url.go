package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrNotFound    = errors.New("short url not found")
	ErrCodeExists  = errors.New("short code already exists")
	ErrInvalidURL  = errors.New("invalid target url: must be http or https")
	ErrInvalidCode = errors.New("invalid custom code: use 3-32 alphanumeric, dash, or underscore characters")
	ErrExpired     = errors.New("short url has expired")
)

// ShortURL represents a shortened link record.
type ShortURL struct {
	Code      string     `json:"code"`
	ShortLink string     `json:"short_link,omitempty"`
	TargetURL string     `json:"target_url"`
	CreatedAt time.Time  `json:"created_at"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// IsExpired reports whether the link has passed its expiration timestamp.
func (u ShortURL) IsExpired(now time.Time) bool {
	return u.ExpiresAt != nil && now.After(*u.ExpiresAt)
}

// ClickEvent captures a single redirect hit for analytics.
type ClickEvent struct {
	Code      string    `json:"code"`
	ClickedAt time.Time `json:"clicked_at"`
	Referrer  string    `json:"referrer"`
	UserAgent string    `json:"user_agent"`
	IPAddress string    `json:"ip_address"`
}

// ReferrerStat summarizes clicks grouped by referrer.
type ReferrerStat struct {
	Referrer string `json:"referrer"`
	Count    int64  `json:"count"`
}

// AnalyticsSummary aggregates click metrics for a short URL.
type AnalyticsSummary struct {
	Code         string         `json:"code"`
	TargetURL    string         `json:"target_url"`
	TotalClicks  int64          `json:"total_clicks"`
	TopReferrers []ReferrerStat `json:"top_referrers"`
	RecentClicks []ClickEvent   `json:"recent_clicks"`
}

// URLRepository defines the persistence port.
type URLRepository interface {
	Create(ctx context.Context, u ShortURL) error
	GetByCode(ctx context.Context, code string) (ShortURL, error)
	List(ctx context.Context, limit int) ([]ShortURL, error)
	Delete(ctx context.Context, code string) error
	RecordClick(ctx context.Context, ev ClickEvent) error
	GetAnalytics(ctx context.Context, code string, recentLimit int) (AnalyticsSummary, error)
}

// Cache defines the read-through cache port.
type Cache interface {
	Get(ctx context.Context, code string) (ShortURL, bool, error)
	Set(ctx context.Context, u ShortURL, ttl time.Duration) error
	Delete(ctx context.Context, code string) error
}
