package persistence

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fitlog-v2/record/internal/domain/entity"
	"fitlog-v2/record/internal/domain/repository"
)

const selectLifestyle = `SELECT recorded_on, exercise, meal, sleep, snack, stress FROM lifestyle_records `

type LifestyleRecordRepository struct {
	pool *pgxpool.Pool
}

func NewLifestyleRecordRepository(pool *pgxpool.Pool) *LifestyleRecordRepository {
	return &LifestyleRecordRepository{pool: pool}
}

func (r *LifestyleRecordRepository) Save(ctx context.Context, record entity.LifestyleRecord) error {
	l := record.Lifestyle
	_, err := r.pool.Exec(ctx,
		`INSERT INTO lifestyle_records (user_id, recorded_on, exercise, meal, sleep, snack, stress)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 ON CONFLICT (user_id, recorded_on) DO UPDATE SET
		   exercise = EXCLUDED.exercise, meal = EXCLUDED.meal, sleep = EXCLUDED.sleep,
		   snack = EXCLUDED.snack, stress = EXCLUDED.stress, updated_at = now()`,
		[16]byte(record.UserID), record.Date, l.Exercise, l.Meal, l.Sleep, l.Snack, l.Stress)
	if err != nil {
		return fmt.Errorf("upsert lifestyle record: %w", err)
	}
	return nil
}

func (r *LifestyleRecordRepository) Find(ctx context.Context, userID uuid.UUID, date time.Time) (entity.LifestyleRecord, error) {
	row := r.pool.QueryRow(ctx, selectLifestyle+`WHERE user_id = $1 AND recorded_on = $2`, [16]byte(userID), date)
	record, err := scanLifestyle(row, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.LifestyleRecord{}, repository.ErrNotFound
	}
	return record, err
}

func (r *LifestyleRecordRepository) ListRecent(ctx context.Context, userID uuid.UUID, limit int) ([]entity.LifestyleRecord, error) {
	rows, err := r.pool.Query(ctx,
		selectLifestyle+`WHERE user_id = $1 ORDER BY recorded_on DESC LIMIT $2`, [16]byte(userID), limit)
	if err != nil {
		return nil, fmt.Errorf("query lifestyle records: %w", err)
	}
	defer rows.Close()

	var records []entity.LifestyleRecord
	for rows.Next() {
		record, err := scanLifestyle(rows, userID)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read lifestyle records: %w", err)
	}
	return records, nil
}

func scanLifestyle(row pgx.Row, userID uuid.UUID) (entity.LifestyleRecord, error) {
	record := entity.LifestyleRecord{UserID: userID}
	l := &record.Lifestyle
	if err := row.Scan(&record.Date, &l.Exercise, &l.Meal, &l.Sleep, &l.Snack, &l.Stress); err != nil {
		return entity.LifestyleRecord{}, fmt.Errorf("scan lifestyle record: %w", err)
	}
	return record, nil
}
