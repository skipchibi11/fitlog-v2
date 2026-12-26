package persistence

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"fitlog-v2/record/internal/domain/entity"
	"fitlog-v2/record/internal/domain/valueobject"
)

type WeightRecordRepository struct {
	pool *pgxpool.Pool
}

func NewWeightRecordRepository(pool *pgxpool.Pool) *WeightRecordRepository {
	return &WeightRecordRepository{pool: pool}
}

func (r *WeightRecordRepository) Save(ctx context.Context, record entity.WeightRecord) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO weight_records (id, user_id, weight_kg, measured_at) VALUES ($1, $2, $3, $4)`,
		[16]byte(record.ID), [16]byte(record.UserID), record.Weight.Kg(), record.MeasuredAt)
	if err != nil {
		return fmt.Errorf("insert weight record: %w", err)
	}
	return nil
}

func (r *WeightRecordRepository) ListRecent(ctx context.Context, userID uuid.UUID, limit int) ([]entity.WeightRecord, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, weight_kg, measured_at FROM weight_records
		 WHERE user_id = $1 ORDER BY measured_at DESC, id DESC LIMIT $2`,
		[16]byte(userID), limit)
	if err != nil {
		return nil, fmt.Errorf("query weight records: %w", err)
	}
	defer rows.Close()

	var records []entity.WeightRecord
	for rows.Next() {
		record := entity.WeightRecord{UserID: userID}
		var kg float64
		if err := rows.Scan((*[16]byte)(&record.ID), &kg, &record.MeasuredAt); err != nil {
			return nil, fmt.Errorf("scan weight record: %w", err)
		}
		if record.Weight, err = valueobject.NewWeight(kg); err != nil {
			return nil, fmt.Errorf("restore weight record: %w", err)
		}
		record.MeasuredAt = record.MeasuredAt.UTC()
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read weight records: %w", err)
	}
	return records, nil
}
