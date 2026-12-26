package usecase

import (
	"context"
	"time"
	"uuid"

	"fitlog-v2/record/internal/domain/entity"
	"fitlog-v2/record/internal/domain/repository"
	"fitlog-v2/record/internal/domain/valueobject"
)

type Lifestyles struct {
	repo repository.LifestyleRecordRepository
	now  func() time.Time
}

func NewLifestyles(repo repository.LifestyleRecordRepository, now func() time.Time) *Lifestyles {
	return &Lifestyles{repo: repo, now: now}
}

// Save はその日の生活習慣を登録する。登録済みなら修正として置き換える。
func (u *Lifestyles) Save(ctx context.Context, userID uuid.UUID, date time.Time, lifestyle valueobject.Lifestyle) (entity.LifestyleRecord, error) {
	record, err := entity.NewLifestyleRecord(userID, date, lifestyle, u.now())
	if err != nil {
		return entity.LifestyleRecord{}, err
	}
	if err := u.repo.Save(ctx, record); err != nil {
		return entity.LifestyleRecord{}, err
	}
	return record, nil
}

func (u *Lifestyles) Get(ctx context.Context, userID uuid.UUID, date time.Time) (entity.LifestyleRecord, error) {
	return u.repo.Find(ctx, userID, date)
}

func (u *Lifestyles) List(ctx context.Context, userID uuid.UUID, limit int) ([]entity.LifestyleRecord, error) {
	if limit < 1 || limit > MaxListLimit {
		return nil, ErrInvalidLimit
	}
	return u.repo.ListRecent(ctx, userID, limit)
}
