package valueobject

import (
	"errors"
	"testing"
)

func TestLifestyleValidate(t *testing.T) {
	valid := Lifestyle{Exercise: LevelLow, Meal: LevelNormal, Sleep: LevelHigh, Snack: SnackNone, Stress: LevelLow}
	if err := valid.Validate(); err != nil {
		t.Errorf("valid lifestyle: %v", err)
	}
	tests := map[string]func(*Lifestyle){
		"missing exercise": func(l *Lifestyle) { l.Exercise = "" },
		"unknown meal":     func(l *Lifestyle) { l.Meal = "huge" },
		"sleep none":       func(l *Lifestyle) { l.Sleep = "none" },
		"snack normal":     func(l *Lifestyle) { l.Snack = "normal" },
		"missing stress":   func(l *Lifestyle) { l.Stress = "" },
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			l := valid
			change(&l)
			if err := l.Validate(); !errors.Is(err, ErrInvalidLifestyle) {
				t.Errorf("err = %v, want ErrInvalidLifestyle", err)
			}
		})
	}
}
