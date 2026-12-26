package persistence

import (
	"context"
	"os"
	"slices"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"fitlog-v2/record/internal/domain/entity"
	"fitlog-v2/record/internal/domain/valueobject"
)

// openTestPool はテスト用のDBに接続する。マイグレーション済みのDBが必要なため、
// TEST_DATABASE_URLがなければテストをスキップする。
func openTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	pool, err := NewPool(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestWeightRecordRepository(t *testing.T) {
	pool := openTestPool(t)
	ctx := context.Background()

	// 毎回新しいユーザーを使い、既存データに影響を与えない
	userID, otherID := uuid.New(), uuid.New()
	defer func() {
		if _, err := pool.Exec(ctx, `DELETE FROM weight_records WHERE user_id IN ($1, $2)`,
			[16]byte(userID), [16]byte(otherID)); err != nil {
			t.Errorf("cleanup: %v", err)
		}
	}()

	repo := NewWeightRecordRepository(pool)
	now := time.Now()
	save := func(user uuid.UUID, kg float64, daysAgo int) entity.WeightRecord {
		t.Helper()
		weight, err := valueobject.NewWeight(kg)
		if err != nil {
			t.Fatal(err)
		}
		record, err := entity.NewWeightRecord(user, weight, now.AddDate(0, 0, -daysAgo), now)
		if err != nil {
			t.Fatal(err)
		}
		if err := repo.Save(ctx, record); err != nil {
			t.Fatal(err)
		}
		return record
	}
	middle := save(userID, 65.4, 2)
	newest := save(userID, 65.1, 1)
	save(userID, 66, 3)
	save(otherID, 80, 0)

	got, err := repo.ListRecent(ctx, userID, 2)
	if err != nil {
		t.Fatal(err)
	}
	if want := []entity.WeightRecord{newest, middle}; !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
