package http

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"fitlog-v2/record/internal/application/usecase"
	"fitlog-v2/record/internal/domain/entity"
)

var testUser = uuid.MustParse("00000000-0000-4000-8000-000000000001")

type memoryRepo struct {
	records []entity.WeightRecord
	err     error
}

func (m *memoryRepo) Save(_ context.Context, r entity.WeightRecord) error {
	if m.err == nil {
		m.records = append(m.records, r)
	}
	return m.err
}

func (m *memoryRepo) ListRecent(_ context.Context, _ uuid.UUID, limit int) ([]entity.WeightRecord, error) {
	return m.records[:min(limit, len(m.records))], m.err
}

func serveWeights(repo *memoryRepo, method, target, contentType, body string) *httptest.ResponseRecorder {
	now := func() time.Time { return time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC) }
	up := pingFunc(func(context.Context) error { return nil })
	router := NewRouter(up, usecase.NewWeights(repo, now), nil, testUser, slog.New(slog.DiscardHandler))
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestCreateAndListWeights(t *testing.T) {
	repo := &memoryRepo{}
	if got := serveWeights(repo, "GET", "/weights", "", ""); strings.TrimSpace(got.Body.String()) != `{"items":[]}` {
		t.Errorf("empty list = %s", got.Body)
	}

	created := serveWeights(repo, "POST", "/weights", "application/json; charset=utf-8",
		`{"weightKg":65.4,"measuredAt":"2026-01-01T07:00:00+09:00"}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("code = %d, body = %s", created.Code, created.Body)
	}
	if len(repo.records) != 1 || repo.records[0].UserID != testUser {
		t.Fatalf("saved = %+v", repo.records)
	}
	want := `{"id":"` + repo.records[0].ID.String() + `","weightKg":65.4,"measuredAt":"2025-12-31T22:00:00Z"}`
	if got := strings.TrimSpace(created.Body.String()); got != want {
		t.Errorf("body = %s, want %s", got, want)
	}
	if got := serveWeights(repo, "GET", "/weights?limit=1", "", ""); strings.TrimSpace(got.Body.String()) != `{"items":[`+want+`]}` {
		t.Errorf("list = %s", got.Body)
	}
}

func TestWeightErrors(t *testing.T) {
	const jsonType = "application/json"
	valid := `{"weightKg":65.4,"measuredAt":"2026-01-01T00:00:00Z"}`
	tests := map[string]struct {
		method, target, contentType, body string
		repoErr                           error
		wantCode                          int
		wantError                         string
	}{
		"form post":      {"POST", "/weights", "text/plain", valid, nil, 415, "unsupported_media_type"},
		"broken json":    {"POST", "/weights", jsonType, `{`, nil, 400, "invalid_json"},
		"too large":      {"POST", "/weights", jsonType, `{"x":"` + strings.Repeat("a", maxBodyBytes) + `"}`, nil, 400, "invalid_json"},
		"missing weight": {"POST", "/weights", jsonType, `{"measuredAt":"2026-01-01T00:00:00Z"}`, nil, 400, "invalid_weight"},
		"missing date":   {"POST", "/weights", jsonType, `{"weightKg":65.4}`, nil, 400, "invalid_measured_at"},
		"future date":    {"POST", "/weights", jsonType, `{"weightKg":65.4,"measuredAt":"2027-01-01T00:00:00Z"}`, nil, 400, "invalid_measured_at"},
		"limit zero":     {"GET", "/weights?limit=0", "", "", nil, 400, "invalid_limit"},
		"limit text":     {"GET", "/weights?limit=x", "", "", nil, 400, "invalid_limit"},
		"save failure":   {"POST", "/weights", jsonType, valid, errors.New("internal-host refused"), 500, "internal"},
		"list failure":   {"GET", "/weights", "", "", errors.New("internal-host refused"), 500, "internal"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := serveWeights(&memoryRepo{err: tt.repoErr}, tt.method, tt.target, tt.contentType, tt.body)
			if got.Code != tt.wantCode || !strings.Contains(got.Body.String(), `"code":"`+tt.wantError+`"`) {
				t.Errorf("got %d %s, want %d %s", got.Code, got.Body, tt.wantCode, tt.wantError)
			}
			if strings.Contains(got.Body.String(), "internal-host") {
				t.Error("response leaks internal detail")
			}
		})
	}
}
