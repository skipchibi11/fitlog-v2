package entity

import (
	"errors"
	"testing"
	"time"
	"uuid"

	"fitlog-v2/record/internal/domain/valueobject"
)

func TestNewWeightRecordMeasuredAt(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	tests := map[string]struct {
		measuredAt time.Time
		wantErr    error
	}{
		"past":              {now.AddDate(0, 0, -1), nil},
		"within clock skew": {now.Add(clockSkew), nil},
		"future":            {now.Add(clockSkew + time.Second), ErrInvalidMeasuredAt},
		"missing":           {time.Time{}, ErrInvalidMeasuredAt},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := NewWeightRecord(uuid.New(), valueobject.Weight{}, tt.measuredAt, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if err == nil && (got.ID == uuid.Nil() || !got.MeasuredAt.Equal(tt.measuredAt)) {
				t.Errorf("unexpected record: %+v", got)
			}
		})
	}
}
