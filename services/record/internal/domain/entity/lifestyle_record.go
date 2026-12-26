package entity

import (
	"errors"
	"time"
	"uuid"

	"fitlog-v2/record/internal/domain/valueobject"
)

// 日付はユーザーの現地のもの。タイムゾーンは受け取らないため、
// 世界で最も日付が早い地域（UTC+14）で当日になっていれば受け付ける。
const earliestTimeZoneOffset = 14 * time.Hour

var ErrInvalidDate = errors.New("date must be YYYY-MM-DD and must not be in the future")

// LifestyleRecord は、あるユーザーの1日の生活習慣。ユーザーと日付で一意に決まる。
type LifestyleRecord struct {
	UserID    uuid.UUID
	Date      time.Time // UTCの0時で日付を表す
	Lifestyle valueobject.Lifestyle
}

func NewLifestyleRecord(userID uuid.UUID, date time.Time, lifestyle valueobject.Lifestyle, now time.Time) (LifestyleRecord, error) {
	if date.IsZero() || date.After(now.UTC().Add(earliestTimeZoneOffset)) {
		return LifestyleRecord{}, ErrInvalidDate
	}
	if err := lifestyle.Validate(); err != nil {
		return LifestyleRecord{}, err
	}
	return LifestyleRecord{UserID: userID, Date: date, Lifestyle: lifestyle}, nil
}
