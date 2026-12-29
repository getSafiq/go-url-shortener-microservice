package handler

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/getSafiq/go-url-shortener-microservice/internal/domain"
	"github.com/getSafiq/go-url-shortener-microservice/internal/repository"
	"github.com/getSafiq/go-url-shortener-microservice/internal/service"
)

func TestHTTPShortenerEndToEnd(t *testing.T) {
	svc := service.NewShortener(
		repository.NewMemoryRepository(),
		repository.NewMemoryCache(),
		"http://localhost:8080",
		time.Minute,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
	srv := httptest.NewServer(NewRouter(svc))
	defer srv.Close()

	// Create short URL
	payload := `{"url":"https://go.dev","custom_code":"golang"}`
	resp, err := http.Post(srv.URL+"/api/v1/urls", "application/json", bytes.NewBufferString(payload))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}

	// Follow redirect without auto-following
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/golang", nil)
	req.Header.Set("Referer", "https://news.ycombinator.com")
	rResp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	rResp.Body.Close()
	if rResp.StatusCode != http.StatusFound || rResp.Header.Get("Location") != "https://go.dev" {
		t.Fatalf("expected 302 to https://go.dev, got %d -> %s", rResp.StatusCode, rResp.Header.Get("Location"))
	}

	// Check analytics
	aResp, err := http.Get(srv.URL + "/api/v1/urls/golang/analytics")
	if err != nil {
		t.Fatal(err)
	}
	defer aResp.Body.Close()
	var stats domain.AnalyticsSummary
	if err := json.NewDecoder(aResp.Body).Decode(&stats); err != nil {
		t.Fatal(err)
	}
	if stats.TotalClicks != 1 {
		t.Fatalf("expected 1 click, got %d", stats.TotalClicks)
	}

	// Verify OpenAPI spec endpoint
	docResp, err := http.Get(srv.URL + "/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	docBody, _ := io.ReadAll(docResp.Body)
	docResp.Body.Close()
	if docResp.StatusCode != http.StatusOK || !strings.Contains(string(docBody), "openapi: 3.1.0") {
		t.Fatalf("expected valid OpenAPI YAML, got status %d", docResp.StatusCode)
	}
}
