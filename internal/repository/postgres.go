package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/getSafiq/go-url-shortener-microservice/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const initSchemaSQL = `
CREATE TABLE IF NOT EXISTS short_urls (
	code        VARCHAR(32) PRIMARY KEY,
	target_url  TEXT NOT NULL,
	created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	expires_at  TIMESTAMPTZ
);
CREATE TABLE IF NOT EXISTS click_events (
	id          BIGSERIAL PRIMARY KEY,
	code        VARCHAR(32) NOT NULL REFERENCES short_urls(code) ON DELETE CASCADE,
	clicked_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	referrer    TEXT NOT NULL DEFAULT '',
	user_agent  TEXT NOT NULL DEFAULT '',
	ip_address  TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_click_events_code_clicked_at ON click_events (code, clicked_at DESC);
`

// PostgresRepository implements domain.URLRepository backed by PostgreSQL.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository connects to Postgres and ensures the schema exists.
func NewPostgresRepository(ctx context.Context, databaseURL string) (*PostgresRepository, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	if _, err := pool.Exec(ctx, initSchemaSQL); err != nil {
		pool.Close()
		return nil, fmt.Errorf("init schema: %w", err)
	}
	return &PostgresRepository{pool: pool}, nil
}

func (p *PostgresRepository) Close() {
	p.pool.Close()
}

func (p *PostgresRepository) Create(ctx context.Context, u domain.ShortURL) error {
	_, err := p.pool.Exec(ctx,
		`INSERT INTO short_urls (code, target_url, created_at, expires_at) VALUES ($1, $2, $3, $4)`,
		u.Code, u.TargetURL, u.CreatedAt, u.ExpiresAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.ErrCodeExists
		}
		return err
	}
	return nil
}

func (p *PostgresRepository) GetByCode(ctx context.Context, code string) (domain.ShortURL, error) {
	var u domain.ShortURL
	err := p.pool.QueryRow(ctx,
		`SELECT code, target_url, created_at, expires_at FROM short_urls WHERE code = $1`, code,
	).Scan(&u.Code, &u.TargetURL, &u.CreatedAt, &u.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ShortURL{}, domain.ErrNotFound
	}
	return u, err
}

func (p *PostgresRepository) List(ctx context.Context, limit int) ([]domain.ShortURL, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := p.pool.Query(ctx,
		`SELECT code, target_url, created_at, expires_at FROM short_urls ORDER BY created_at DESC LIMIT $1`, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.ShortURL
	for rows.Next() {
		var u domain.ShortURL
		if err := rows.Scan(&u.Code, &u.TargetURL, &u.CreatedAt, &u.ExpiresAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (p *PostgresRepository) Delete(ctx context.Context, code string) error {
	tag, err := p.pool.Exec(ctx, `DELETE FROM short_urls WHERE code = $1`, code)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (p *PostgresRepository) RecordClick(ctx context.Context, ev domain.ClickEvent) error {
	_, err := p.pool.Exec(ctx,
		`INSERT INTO click_events (code, clicked_at, referrer, user_agent, ip_address) VALUES ($1, $2, $3, $4, $5)`,
		ev.Code, ev.ClickedAt, ev.Referrer, ev.UserAgent, ev.IPAddress,
	)
	return err
}

func (p *PostgresRepository) GetAnalytics(ctx context.Context, code string, recentLimit int) (domain.AnalyticsSummary, error) {
	u, err := p.GetByCode(ctx, code)
	if err != nil {
		return domain.AnalyticsSummary{}, err
	}

	var total int64
	if err := p.pool.QueryRow(ctx, `SELECT COUNT(*) FROM click_events WHERE code = $1`, code).Scan(&total); err != nil {
		return domain.AnalyticsSummary{}, err
	}

	refRows, err := p.pool.Query(ctx, `
		SELECT COALESCE(NULLIF(referrer, ''), '(direct)') AS ref, COUNT(*) AS cnt
		FROM click_events
		WHERE code = $1
		GROUP BY ref
		ORDER BY cnt DESC, ref ASC
		LIMIT 10
	`, code)
	if err != nil {
		return domain.AnalyticsSummary{}, err
	}
	defer refRows.Close()

	var topRefs []domain.ReferrerStat
	for refRows.Next() {
		var rs domain.ReferrerStat
		if err := refRows.Scan(&rs.Referrer, &rs.Count); err != nil {
			return domain.AnalyticsSummary{}, err
		}
		topRefs = append(topRefs, rs)
	}

	recRows, err := p.pool.Query(ctx, `
		SELECT code, clicked_at, referrer, user_agent, ip_address
		FROM click_events
		WHERE code = $1
		ORDER BY clicked_at DESC
		LIMIT $2
	`, code, recentLimit)
	if err != nil {
		return domain.AnalyticsSummary{}, err
	}
	defer recRows.Close()

	var recent []domain.ClickEvent
	for recRows.Next() {
		var ev domain.ClickEvent
		if err := recRows.Scan(&ev.Code, &ev.ClickedAt, &ev.Referrer, &ev.UserAgent, &ev.IPAddress); err != nil {
			return domain.AnalyticsSummary{}, err
		}
		recent = append(recent, ev)
	}

	return domain.AnalyticsSummary{
		Code:         u.Code,
		TargetURL:    u.TargetURL,
		TotalClicks:  total,
		TopReferrers: topRefs,
		RecentClicks: recent,
	}, nil
}
