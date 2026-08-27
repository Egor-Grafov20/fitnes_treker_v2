package spentenergy

import (
	"errors"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

// WalkingSpentCalories функция расчета калорий при ходьбе
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("Не верное колличество данных!")
	}
	if duration <= 0 {
		return 0, errors.New("Не верное колличество данных!")
	}
	if weight <= 0 {
		return 0, errors.New("Не верное колличество данных!")
	}
	if height <= 0 {
		return 0, errors.New("Не верное колличество данных!")
	}
	meanSpeed := MeanSpeed(steps, height, duration)
	spentCalories := ((weight * meanSpeed * duration.Minutes()) / float64(minInH)) * float64(walkingCaloriesCoefficient)
	return spentCalories, nil
}

// RunningSpentCalories функция расчета калорий при беге
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("Не верное колличество данных!")
	}
	if duration <= 0 {
		return 0, errors.New("Не верное колличество данных!")
	}
	if weight <= 0 {
		return 0, errors.New("Не верное колличество данных!")
	}
	if height <= 0 {
		return 0, errors.New("Не верное колличество данных!")
	}
	meanSpeed := MeanSpeed(steps, height, duration)
	spentCalories := (weight * meanSpeed * duration.Minutes()) / minInH
	return spentCalories, nil
}

// MeanSpeed функция расчета средней скорости
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps < 0 {
		return 0
	}
	if duration <= 0 {
		return 0
	}
	dist := Distance(steps, height)
	return dist / duration.Hours()
}

// WalkingSpentCalories функция расчета дистанции в километрах
func Distance(steps int, height float64) float64 {
	stepLenght := height * stepLengthCoefficient
	return float64(steps) * stepLenght / mInKm
}
