package valueobject

import (
	"errors"
	"math"
	"testing"
)

func TestNewWeight(t *testing.T) {
	for _, kg := range []float64{20, 65.4, 70.1, 299.9, 300} {
		got, err := NewWeight(kg)
		if err != nil || got.Kg() != kg {
			t.Errorf("NewWeight(%v) = %v, %v", kg, got.Kg(), err)
		}
	}
	for _, kg := range []float64{0, -60, 19.9, 300.1, 65.45, math.NaN(), math.Inf(1)} {
		if _, err := NewWeight(kg); !errors.Is(err, ErrInvalidWeight) {
			t.Errorf("NewWeight(%v): err = %v, want ErrInvalidWeight", kg, err)
		}
	}
}
