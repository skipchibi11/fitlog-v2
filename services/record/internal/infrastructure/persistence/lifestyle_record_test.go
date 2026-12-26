package persistence

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
	"uuid"

	"fitlog-v2/record/internal/domain/entity"
	"fitlog-v2/record/internal/domain/repository"
	"fitlog-v2/record/internal/domain/valueobject"
)

func TestLifestyleRecordRepository(t *testing.T) {
	pool := openTestPool(t)
	ctx := context.Background()
	userID, otherID := uuid.New(), uuid.New()
	defer func() {
		if _, err := pool.Exec(ctx, `DELETE FROM lifestyle_records WHERE user_id IN ($1, $2)`,
			[16]byte(userID), [16]byte(otherID)); err != nil {
			t.Errorf("cleanup: %v", err)
		}
	}()

	repo := NewLifestyleRecordRepository(pool)
	save := func(user uuid.UUID, day int, exercise valueobject.Level) entity.LifestyleRecord {
		t.Helper()
		record := entity.LifestyleRecord{
			UserID: user,
			Date:   time.Date(2026, 1, day, 0, 0, 0, 0, time.UTC),
			Lifestyle: valueobject.Lifestyle{
				Exercise: exercise, Meal: "normal", Sleep: "high", Snack: "none", Stress: "low",
			},
		}
		if err := repo.Save(ctx, record); err != nil {
			t.Fatal(err)
		}
		return record
	}
	save(userID, 1, "low")
	first := save(userID, 1, "high") // 同じ日は修正として置き換わる
	second := save(userID, 2, "normal")
	save(otherID, 3, "low")

	got, err := repo.ListRecent(ctx, userID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if want := []entity.LifestyleRecord{second, first}; !slices.Equal(got, want) {
		t.Errorf("list = %+v, want %+v", got, want)
	}
	if found, err := repo.Find(ctx, userID, first.Date); err != nil || found != first {
		t.Errorf("find = %+v, %v, want %+v", found, err, first)
	}
	if _, err := repo.Find(ctx, userID, first.Date.AddDate(0, 0, 2)); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("another user's date: err = %v, want ErrNotFound", err)
	}
}
