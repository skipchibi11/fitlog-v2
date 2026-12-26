// Package repository は記録の永続化に対する、ドメイン側の要求を定義する。
package repository

import (
	"context"
	"uuid"

	"fitlog-v2/record/internal/domain/entity"
)

type WeightRecordRepository interface {
	Save(ctx context.Context, record entity.WeightRecord) error
	// ListRecent は測定日時の新しい順に、最大limit件を返す。
	ListRecent(ctx context.Context, userID uuid.UUID, limit int) ([]entity.WeightRecord, error)
}
