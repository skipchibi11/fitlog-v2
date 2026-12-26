package repository

import (
	"context"
	"errors"
	"time"
	"uuid"

	"fitlog-v2/record/internal/domain/entity"
)

var ErrNotFound = errors.New("record not found")

type LifestyleRecordRepository interface {
	// Save は、同じユーザーと日付の記録があれば置き換える。
	Save(ctx context.Context, record entity.LifestyleRecord) error
	// Find は、記録がなければErrNotFoundを返す。
	Find(ctx context.Context, userID uuid.UUID, date time.Time) (entity.LifestyleRecord, error)
	// ListRecent は日付の新しい順に、最大limit件を返す。
	ListRecent(ctx context.Context, userID uuid.UUID, limit int) ([]entity.LifestyleRecord, error)
}
