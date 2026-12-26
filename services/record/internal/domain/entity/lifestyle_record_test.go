package entity

import (
	"errors"
	"testing"
	"time"
	"uuid"

	"fitlog-v2/record/internal/domain/valueobject"
)

func TestNewLifestyleRecordDate(t *testing.T) {
	lifestyle := valueobject.Lifestyle{Exercise: "low", Meal: "low", Sleep: "low", Snack: "none", Stress: "low"}
	date := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	tests := map[string]struct {
		date, now time.Time
		wantErr   error
	}{
		"today in UTC":          {date, date, nil},
		"already today in +14":  {date, date.Add(-14 * time.Hour), nil},
		"future in every place": {date, date.Add(-14*time.Hour - time.Second), ErrInvalidDate},
		"missing":               {time.Time{}, date, ErrInvalidDate},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := NewLifestyleRecord(uuid.New(), tt.date, lifestyle, tt.now); !errors.Is(err, tt.wantErr) {
				t.Errorf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
