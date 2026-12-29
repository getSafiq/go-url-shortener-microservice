package service

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"math/big"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/getSafiq/go-url-shortener-microservice/internal/domain"
)

const base62Alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

var validCodePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{3,32}$`)

// CreateInput holds parameters for creating a shortened URL.
type CreateInput struct {
	TargetURL  string
	CustomCode string
	TTL        time.Duration
}

// Shortener implements the core URL shortening and analytics use cases.
type Shortener struct {
	repo     domain.URLRepository
	cache    domain.Cache
	baseURL  string
	cacheTTL time.Duration
	codeLen  int
	logger   *slog.Logger
	now      func() time.Time
}

// NewShortener constructs a Shortener service.
func NewShortener(repo domain.URLRepository, cache domain.Cache, baseURL string, cacheTTL time.Duration, logger *slog.Logger) *Shortener {
	if cacheTTL <= 0 {
		cacheTTL = 10 * time.Minute
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &Shortener{
		repo:     repo,
		cache:    cache,
		baseURL:  strings.TrimRight(baseURL, "/"),
		cacheTTL: cacheTTL,
		codeLen:  7,
		logger:   logger,
		now:      time.Now,
	}
}

// Shorten validates the URL, generates or verifies the code, persists it, and warms the cache.
func (s *Shortener) Shorten(ctx context.Context, in CreateInput) (domain.ShortURL, error) {
	if err := validateTargetURL(in.TargetURL); err != nil {
		return domain.ShortURL{}, err
	}

	now := s.now().UTC()
	var expiresAt *time.Time
	if in.TTL > 0 {
		t := now.Add(in.TTL)
		expiresAt = &t
	}

	if in.CustomCode != "" {
		if !validCodePattern.MatchString(in.CustomCode) {
			return domain.ShortURL{}, domain.ErrInvalidCode
		}
		u := domain.ShortURL{
			Code:      in.CustomCode,
			TargetURL: in.TargetURL,
			CreatedAt: now,
			ExpiresAt: expiresAt,
		}
		if err := s.repo.Create(ctx, u); err != nil {
			return domain.ShortURL{}, err
		}
		s.cacheSet(ctx, u)
		u.ShortLink = s.formatLink(u.Code)
		return u, nil
	}

	for attempt := 0; attempt < 5; attempt++ {
		code, err := generateBase62(s.codeLen)
		if err != nil {
			return domain.ShortURL{}, err
		}
		u := domain.ShortURL{
			Code:      code,
			TargetURL: in.TargetURL,
			CreatedAt: now,
			ExpiresAt: expiresAt,
		}
		err = s.repo.Create(ctx, u)
		if errors.Is(err, domain.ErrCodeExists) {
			continue
		}
		if err != nil {
			return domain.ShortURL{}, err
		}
		s.cacheSet(ctx, u)
		u.ShortLink = s.formatLink(u.Code)
		return u, nil
	}
	return domain.ShortURL{}, domain.ErrCodeExists
}

// Resolve looks up the target URL (cache-aside), checks expiry, and records the click event.
func (s *Shortener) Resolve(ctx context.Context, code, referrer, userAgent, ip string) (domain.ShortURL, error) {
	u, err := s.Get(ctx, code)
	if err != nil {
		return domain.ShortURL{}, err
	}
	if u.IsExpired(s.now().UTC()) {
		return domain.ShortURL{}, domain.ErrExpired
	}
	ev := domain.ClickEvent{
		Code:      code,
		ClickedAt: s.now().UTC(),
		Referrer:  referrer,
		UserAgent: userAgent,
		IPAddress: ip,
	}
	if err := s.repo.RecordClick(ctx, ev); err != nil {
		s.logger.Warn("failed to record click event", "code", code, "error", err)
	}
	return u, nil
}

// Get retrieves metadata for a short URL without incrementing click analytics.
func (s *Shortener) Get(ctx context.Context, code string) (domain.ShortURL, error) {
	if s.cache != nil {
		if u, hit, err := s.cache.Get(ctx, code); err == nil && hit {
			u.ShortLink = s.formatLink(u.Code)
			return u, nil
		}
	}
	u, err := s.repo.GetByCode(ctx, code)
	if err != nil {
		return domain.ShortURL{}, err
	}
	s.cacheSet(ctx, u)
	u.ShortLink = s.formatLink(u.Code)
	return u, nil
}

// List returns recently created short URLs.
func (s *Shortener) List(ctx context.Context, limit int) ([]domain.ShortURL, error) {
	items, err := s.repo.List(ctx, limit)
	if err != nil {
		return nil, err
	}
	for i := range items {
		items[i].ShortLink = s.formatLink(items[i].Code)
	}
	return items, nil
}

// Delete removes the URL from persistence and invalidates the cache.
func (s *Shortener) Delete(ctx context.Context, code string) error {
	if err := s.repo.Delete(ctx, code); err != nil {
		return err
	}
	if s.cache != nil {
		if err := s.cache.Delete(ctx, code); err != nil {
			s.logger.Warn("cache delete failed", "code", code, "error", err)
		}
	}
	return nil
}

// Analytics returns aggregated click statistics for code.
func (s *Shortener) Analytics(ctx context.Context, code string) (domain.AnalyticsSummary, error) {
	return s.repo.GetAnalytics(ctx, code, 20)
}

func (s *Shortener) cacheSet(ctx context.Context, u domain.ShortURL) {
	if s.cache == nil {
		return
	}
	if err := s.cache.Set(ctx, u, s.cacheTTL); err != nil {
		s.logger.Warn("cache set failed", "code", u.Code, "error", err)
	}
}

func (s *Shortener) formatLink(code string) string {
	if s.baseURL == "" {
		return "/" + code
	}
	return s.baseURL + "/" + code
}

func validateTargetURL(raw string) error {
	u, err := url.ParseRequestURI(strings.TrimSpace(raw))
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return domain.ErrInvalidURL
	}
	return nil
}

func generateBase62(length int) (string, error) {
	max := big.NewInt(int64(len(base62Alphabet)))
	out := make([]byte, length)
	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		out[i] = base62Alphabet[n.Int64()]
	}
	return string(out), nil
}
