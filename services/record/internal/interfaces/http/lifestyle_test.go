package http

import (
	"context"
	"errors"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"fitlog-v2/record/internal/application/usecase"
	"fitlog-v2/record/internal/domain/entity"
	"fitlog-v2/record/internal/domain/repository"
)

type memoryLifestyles struct {
	records map[time.Time]entity.LifestyleRecord
	err     error
}

func (m *memoryLifestyles) Save(_ context.Context, r entity.LifestyleRecord) error {
	if m.err == nil {
		m.records[r.Date] = r
	}
	return m.err
}

func (m *memoryLifestyles) Find(_ context.Context, _ uuid.UUID, date time.Time) (entity.LifestyleRecord, error) {
	if r, ok := m.records[date]; ok {
		return r, nil
	}
	return entity.LifestyleRecord{}, repository.ErrNotFound
}

func (m *memoryLifestyles) ListRecent(context.Context, uuid.UUID, int) ([]entity.LifestyleRecord, error) {
	var records []entity.LifestyleRecord
	for _, r := range m.records {
		records = append(records, r)
	}
	return records, m.err
}

func serveLifestyles(repo *memoryLifestyles, method, target, body string) (int, string) {
	now := func() time.Time { return time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC) }
	router := NewRouter(nil, nil, usecase.NewLifestyles(repo, now), testUser, slog.New(slog.DiscardHandler))
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec.Code, strings.TrimSpace(rec.Body.String())
}

func TestSaveLifestyleReplacesSameDate(t *testing.T) {
	repo := &memoryLifestyles{records: map[time.Time]entity.LifestyleRecord{}}
	const (
		path   = "/lifestyles/2026-01-01"
		first  = `"exercise":"low","meal":"normal","sleep":"high","snack":"none","stress":"low"}`
		second = `"exercise":"high","meal":"normal","sleep":"high","snack":"low","stress":"high"}`
	)
	for _, fields := range []string{first, second} {
		want := `{"date":"2026-01-01",` + fields
		if code, body := serveLifestyles(repo, "PUT", path, "{"+fields); code != 200 || body != want {
			t.Fatalf("put = %d %s, want %s", code, body, want)
		}
		if code, body := serveLifestyles(repo, "GET", path, ""); code != 200 || body != want {
			t.Errorf("get = %d %s, want %s", code, body, want)
		}
		if code, body := serveLifestyles(repo, "GET", "/lifestyles", ""); code != 200 || body != `{"items":[`+want+`]}` {
			t.Errorf("list = %d %s", code, body)
		}
	}
}

func TestLifestyleErrors(t *testing.T) {
	const valid = `{"exercise":"low","meal":"normal","sleep":"high","snack":"none","stress":"low"}`
	tests := map[string]struct {
		method, target, body string
		repoErr              error
		wantCode             int
		wantError            string
	}{
		"missing stress": {"PUT", "/lifestyles/2026-01-01", strings.Replace(valid, `,"stress":"low"`, "", 1), nil, 400, "invalid_lifestyle"},
		"broken json":    {"PUT", "/lifestyles/2026-01-01", "{", nil, 400, "invalid_json"},
		"invalid date":   {"PUT", "/lifestyles/2026-02-30", valid, nil, 400, "invalid_date"},
		"future date":    {"PUT", "/lifestyles/2026-01-03", valid, nil, 400, "invalid_date"},
		"not recorded":   {"GET", "/lifestyles/2026-01-01", "", nil, 404, "not_found"},
		"invalid limit":  {"GET", "/lifestyles?limit=101", "", nil, 400, "invalid_limit"},
		"save failure":   {"PUT", "/lifestyles/2026-01-01", valid, errors.New("internal-host refused"), 500, "internal"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			repo := &memoryLifestyles{records: map[time.Time]entity.LifestyleRecord{}, err: tt.repoErr}
			code, body := serveLifestyles(repo, tt.method, tt.target, tt.body)
			if code != tt.wantCode || !strings.Contains(body, `"code":"`+tt.wantError+`"`) || strings.Contains(body, "internal-host") {
				t.Errorf("got %d %s, want %d %s", code, body, tt.wantCode, tt.wantError)
			}
		})
	}
}
