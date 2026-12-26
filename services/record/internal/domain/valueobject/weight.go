// Package valueobject は記録を構成する値と、その制約を表す。
package valueobject

import (
	"errors"
	"math"
)

// 人の体重としてありえない入力（単位の間違いや桁の誤り）を防ぐための範囲。
const (
	minWeightKg = 20
	maxWeightKg = 300
)

var ErrInvalidWeight = errors.New("weight must be 20.0-300.0 kg with at most one decimal place")

// Weight は0.1kg単位の体重。誤差を避けるため整数で保持する。
type Weight struct {
	tenthsOfKg int
}

func NewWeight(kg float64) (Weight, error) {
	// NaNも拒否できるよう、範囲内であることを条件にする
	if !(kg >= minWeightKg && kg <= maxWeightKg) {
		return Weight{}, ErrInvalidWeight
	}
	tenths := math.Round(kg * 10)
	if math.Abs(kg*10-tenths) > 1e-6 {
		return Weight{}, ErrInvalidWeight
	}
	return Weight{tenthsOfKg: int(tenths)}, nil
}

func (w Weight) Kg() float64 { return float64(w.tenthsOfKg) / 10 }
