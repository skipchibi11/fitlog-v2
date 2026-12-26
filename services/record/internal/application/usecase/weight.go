// Package usecase は record-service のユースケースを提供する。
package usecase

import (
	"context"
	"errors"
	"time"
	"uuid"

	"fitlog-v2/record/internal/domain/entity"
	"fitlog-v2/record/internal/domain/repository"
	"fitlog-v2/record/internal/domain/valueobject"
)

const MaxListLimit = 100

var ErrInvalidLimit = errors.New("limit must be 1-100")

type Weights struct {
	repo repository.WeightRecordRepository
	now  func() time.Time
}

func NewWeights(repo repository.WeightRecordRepository, now func() time.Time) *Weights {
	return &Weights{repo: repo, now: now}
}

func (u *Weights) Record(ctx context.Context, userID uuid.UUID, kg float64, measuredAt time.Time) (entity.WeightRecord, error) {
	weight, err := valueobject.NewWeight(kg)
	if err != nil {
		return entity.WeightRecord{}, err
	}
	record, err := entity.NewWeightRecord(userID, weight, measuredAt, u.now())
	if err != nil {
		return entity.WeightRecord{}, err
	}
	if err := u.repo.Save(ctx, record); err != nil {
		return entity.WeightRecord{}, err
	}
	return record, nil
}

func (u *Weights) List(ctx context.Context, userID uuid.UUID, limit int) ([]entity.WeightRecord, error) {
	if limit < 1 || limit > MaxListLimit {
		return nil, ErrInvalidLimit
	}
	return u.repo.ListRecent(ctx, userID, limit)
}
