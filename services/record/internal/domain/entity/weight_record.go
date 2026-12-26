// Package entity はユーザーの記録を表す。
package entity

import (
	"errors"
	"time"
	"uuid"

	"fitlog-v2/record/internal/domain/valueobject"
)

// 端末とサーバーの時計のずれとして許容する幅。
const clockSkew = 5 * time.Minute

var ErrInvalidMeasuredAt = errors.New("measuredAt is required and must not be in the future")

// WeightRecord は、あるユーザーがある日時に測った体重の事実。
type WeightRecord struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	Weight     valueobject.Weight
	MeasuredAt time.Time
}

func NewWeightRecord(userID uuid.UUID, weight valueobject.Weight, measuredAt, now time.Time) (WeightRecord, error) {
	if measuredAt.IsZero() || measuredAt.After(now.Add(clockSkew)) {
		return WeightRecord{}, ErrInvalidMeasuredAt
	}
	return WeightRecord{
		ID:     uuid.NewV7(),
		UserID: userID,
		Weight: weight,
		// DBの精度に合わせ、登録時の応答と履歴の値を一致させる
		MeasuredAt: measuredAt.UTC().Truncate(time.Microsecond),
	}, nil
}
