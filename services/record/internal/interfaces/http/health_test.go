package http

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type pingFunc func(context.Context) error

func (f pingFunc) Ping(ctx context.Context) error { return f(ctx) }

func TestHealth(t *testing.T) {
	up := pingFunc(func(context.Context) error { return nil })
	down := pingFunc(func(context.Context) error { return errors.New("internal-host refused") })

	tests := map[string]struct {
		method, path string
		db           Pinger
		wantCode     int
		wantBody     string
	}{
		"live":                   {"GET", "/health/live", up, 200, `{"status":"ok","service":"record-service"}`},
		"live ignores database":  {"GET", "/health/live", down, 200, `{"status":"ok","service":"record-service"}`},
		"ready":                  {"GET", "/health/ready", up, 200, `{"status":"ok","service":"record-service","checks":{"database":"ok"}}`},
		"not ready hides detail": {"GET", "/health/ready", down, 503, `{"status":"unavailable","service":"record-service","checks":{"database":"unavailable"}}`},
		"method not allowed":     {"POST", "/health/live", up, 405, "Method Not Allowed"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			NewRouter(tt.db, nil, nil, testUser, slog.New(slog.DiscardHandler)).ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))
			if rec.Code != tt.wantCode {
				t.Errorf("code = %d, want %d", rec.Code, tt.wantCode)
			}
			if got := strings.TrimSpace(rec.Body.String()); got != tt.wantBody {
				t.Errorf("body = %s, want %s", got, tt.wantBody)
			}
			if tt.wantCode != http.StatusMethodNotAllowed && rec.Header().Get("Content-Type") != "application/json" {
				t.Errorf("Content-Type = %q", rec.Header().Get("Content-Type"))
			}
		})
	}
}

func TestReadyBoundsDatabaseCheck(t *testing.T) {
	db := pingFunc(func(ctx context.Context) error {
		if _, ok := ctx.Deadline(); !ok {
			t.Error("Ping must be called with a deadline")
		}
		return nil
	})
	NewRouter(db, nil, nil, testUser, slog.New(slog.DiscardHandler)).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/health/ready", nil))
}
