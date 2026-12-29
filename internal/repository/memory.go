package repository

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/getSafiq/go-url-shortener-microservice/internal/domain"
)

// MemoryRepository is a concurrency-safe in-memory URLRepository for tests and local dev.
type MemoryRepository struct {
	mu     sync.RWMutex
	urls   map[string]domain.ShortURL
	clicks map[string][]domain.ClickEvent
}

// NewMemoryRepository initializes an empty MemoryRepository.
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		urls:   make(map[string]domain.ShortURL),
		clicks: make(map[string][]domain.ClickEvent),
	}
}

func (m *MemoryRepository) Create(_ context.Context, u domain.ShortURL) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.urls[u.Code]; exists {
		return domain.ErrCodeExists
	}
	m.urls[u.Code] = u
	return nil
}

func (m *MemoryRepository) GetByCode(_ context.Context, code string) (domain.ShortURL, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	u, ok := m.urls[code]
	if !ok {
		return domain.ShortURL{}, domain.ErrNotFound
	}
	return u, nil
}

func (m *MemoryRepository) List(_ context.Context, limit int) ([]domain.ShortURL, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]domain.ShortURL, 0, len(m.urls))
	for _, u := range m.urls {
		out = append(out, u)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (m *MemoryRepository) Delete(_ context.Context, code string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.urls[code]; !ok {
		return domain.ErrNotFound
	}
	delete(m.urls, code)
	delete(m.clicks, code)
	return nil
}

func (m *MemoryRepository) RecordClick(_ context.Context, ev domain.ClickEvent) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.urls[ev.Code]; !ok {
		return domain.ErrNotFound
	}
	m.clicks[ev.Code] = append(m.clicks[ev.Code], ev)
	return nil
}

func (m *MemoryRepository) GetAnalytics(_ context.Context, code string, recentLimit int) (domain.AnalyticsSummary, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	u, ok := m.urls[code]
	if !ok {
		return domain.AnalyticsSummary{}, domain.ErrNotFound
	}
	events := m.clicks[code]
	refCounts := make(map[string]int64)
	for _, ev := range events {
		ref := ev.Referrer
		if ref == "" {
			ref = "(direct)"
		}
		refCounts[ref]++
	}
	topRefs := make([]domain.ReferrerStat, 0, len(refCounts))
	for ref, cnt := range refCounts {
		topRefs = append(topRefs, domain.ReferrerStat{Referrer: ref, Count: cnt})
	}
	sort.Slice(topRefs, func(i, j int) bool {
		if topRefs[i].Count != topRefs[j].Count {
			return topRefs[i].Count > topRefs[j].Count
		}
		return topRefs[i].Referrer < topRefs[j].Referrer
	})

	recent := make([]domain.ClickEvent, 0)
	for i := len(events) - 1; i >= 0 && len(recent) < recentLimit; i-- {
		recent = append(recent, events[i])
	}

	return domain.AnalyticsSummary{
		Code:         u.Code,
		TargetURL:    u.TargetURL,
		TotalClicks:  int64(len(events)),
		TopReferrers: topRefs,
		RecentClicks: recent,
	}, nil
}

type cacheItem struct {
	val       domain.ShortURL
	expiresAt time.Time
}

// MemoryCache is an in-memory implementation of domain.Cache.
type MemoryCache struct {
	mu    sync.RWMutex
	items map[string]cacheItem
}

func NewMemoryCache() *MemoryCache {
	return &MemoryCache{items: make(map[string]cacheItem)}
}

func (c *MemoryCache) Get(_ context.Context, code string) (domain.ShortURL, bool, error) {
	c.mu.RLock()
	it, ok := c.items[code]
	c.mu.RUnlock()
	if !ok || time.Now().After(it.expiresAt) {
		return domain.ShortURL{}, false, nil
	}
	return it.val, true, nil
}

func (c *MemoryCache) Set(_ context.Context, u domain.ShortURL, ttl time.Duration) error {
	c.mu.Lock()
	c.items[u.Code] = cacheItem{val: u, expiresAt: time.Now().Add(ttl)}
	c.mu.Unlock()
	return nil
}

func (c *MemoryCache) Delete(_ context.Context, code string) error {
	c.mu.Lock()
	delete(c.items, code)
	c.mu.Unlock()
	return nil
}
