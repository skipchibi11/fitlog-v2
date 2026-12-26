package valueobject

import "errors"

var ErrInvalidLifestyle = errors.New("exercise, meal, sleep and stress must be low, normal or high; snack must be none, low or high")

// Level は、本人の感覚による3段階の評価。
type Level string

const (
	LevelLow    Level = "low"
	LevelNormal Level = "normal"
	LevelHigh   Level = "high"
)

func (l Level) valid() bool { return l == LevelLow || l == LevelNormal || l == LevelHigh }

// SnackLevel は間食の量。食べない日があるため、Levelとは選択肢が異なる。
type SnackLevel string

const (
	SnackNone SnackLevel = "none"
	SnackLow  SnackLevel = "low"
	SnackHigh SnackLevel = "high"
)

func (s SnackLevel) valid() bool { return s == SnackNone || s == SnackLow || s == SnackHigh }

// Lifestyle は1日の生活習慣。全項目が必須。
type Lifestyle struct {
	Exercise Level
	Meal     Level
	Sleep    Level
	Snack    SnackLevel
	Stress   Level
}

func (l Lifestyle) Validate() error {
	if l.Exercise.valid() && l.Meal.valid() && l.Sleep.valid() && l.Snack.valid() && l.Stress.valid() {
		return nil
	}
	return ErrInvalidLifestyle
}
