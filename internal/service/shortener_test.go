package service

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/getSafiq/go-url-shortener-microservice/internal/domain"
	"github.com/getSafiq/go-url-shortener-microservice/internal/repository"
)

func TestShortenResolveAndAnalytics(t *testing.T) {
	repo := repository.NewMemoryRepository()
	cache := repository.NewMemoryCache()
	svc := NewShortener(repo, cache, "http://sho.rt", time.Minute, slog.New(slog.NewTextHandler(io.Discard, nil)))

	ctx := context.Background()
	created, err := svc.Shorten(ctx, CreateInput{
		TargetURL:  "https://github.com/getSafiq",
		CustomCode: "safiq",
	})
	if err != nil {
		t.Fatalf("Shorten: %v", err)
	}
	if created.ShortLink != "http://sho.rt/safiq" {
		t.Fatalf("unexpected short_link: %s", created.ShortLink)
	}

	// Duplicate custom code returns ErrCodeExists
	if _, err := svc.Shorten(ctx, CreateInput{TargetURL: "https://example.com", CustomCode: "safiq"}); !errors.Is(err, domain.ErrCodeExists) {
		t.Fatalf("expected ErrCodeExists, got %v", err)
	}

	// Resolve twice with different referrers
	if _, err := svc.Resolve(ctx, "safiq", "https://linkedin.com", "curl/8", "127.0.0.1"); err != nil {
		t.Fatalf("Resolve 1: %v", err)
	}
	if _, err := svc.Resolve(ctx, "safiq", "https://linkedin.com", "curl/8", "127.0.0.1"); err != nil {
		t.Fatalf("Resolve 2: %v", err)
	}

	stats, err := svc.Analytics(ctx, "safiq")
	if err != nil {
		t.Fatalf("Analytics: %v", err)
	}
	if stats.TotalClicks != 2 {
		t.Fatalf("expected 2 total clicks, got %d", stats.TotalClicks)
	}
	if len(stats.TopReferrers) != 1 || stats.TopReferrers[0].Referrer != "https://linkedin.com" {
		t.Fatalf("unexpected top referrers: %+v", stats.TopReferrers)
	}
}

func TestExpirationAndDelete(t *testing.T) {
	repo := repository.NewMemoryRepository()
	cache := repository.NewMemoryCache()
	svc := NewShortener(repo, cache, "http://sho.rt", time.Minute, slog.New(slog.NewTextHandler(io.Discard, nil)))

	now := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return now }

	ctx := context.Background()
	u, err := svc.Shorten(ctx, CreateInput{TargetURL: "https://example.org", TTL: time.Minute})
	if err != nil {
		t.Fatalf("Shorten: %v", err)
	}

	// Advance past expiry
	now = now.Add(2 * time.Minute)
	if _, err := svc.Resolve(ctx, u.Code, "", "", ""); !errors.Is(err, domain.ErrExpired) {
		t.Fatalf("expected ErrExpired, got %v", err)
	}

	if err := svc.Delete(ctx, u.Code); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := svc.Get(ctx, u.Code); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}
