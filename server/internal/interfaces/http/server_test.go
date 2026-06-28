package http

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"finance-terminal/server/internal/application/queries"
)

// stubProvider implements domain/marketdata.Provider for HTTP-layer tests,
// with a toggleable failure to exercise the degraded path.
type stubProvider struct {
	name    string
	pingErr error
}

func (s stubProvider) Name() string               { return s.name }
func (s stubProvider) Ping(context.Context) error { return s.pingErr }

func newTestServer(p stubProvider) *Server {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewServer(log, "", queries.NewPingHandler(p))
}

func TestHealthz(t *testing.T) {
	srv := newTestServer(stubProvider{name: "stub"})

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["status"] != "ok" {
		t.Errorf("status = %q, want %q", body["status"], "ok")
	}
}

func TestPingEndpoint(t *testing.T) {
	tests := []struct {
		name       string
		provider   stubProvider
		wantCode   int
		wantStatus string
	}{
		{
			name:       "healthy",
			provider:   stubProvider{name: "stub"},
			wantCode:   http.StatusOK,
			wantStatus: "ok",
		},
		{
			name:       "degraded",
			provider:   stubProvider{name: "stub", pingErr: errProviderDown},
			wantCode:   http.StatusServiceUnavailable,
			wantStatus: "degraded",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := newTestServer(tc.provider)

			req := httptest.NewRequest(http.MethodGet, "/api/ping", nil)
			rec := httptest.NewRecorder()
			srv.Handler().ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantCode)
			}
			var body queries.PingResult
			if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if body.Status != tc.wantStatus {
				t.Errorf("result status = %q, want %q", body.Status, tc.wantStatus)
			}
			if body.Provider != "stub" {
				t.Errorf("provider = %q, want %q", body.Provider, "stub")
			}
		})
	}
}

var errProviderDown = errTest("provider down")

type errTest string

func (e errTest) Error() string { return string(e) }
