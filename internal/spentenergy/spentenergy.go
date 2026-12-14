package spentenergy

import (
	"time"
	"fmt"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("некорректные данные о количестве шагов")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("некорректные данные о весе спортсмена")
	}
	if height <= 0 {
		return 0, fmt.Errorf("некорректные данные о росте спортсмена")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("некорректные данные о длительности тренировки")
	}
	meanSpeed := MeanSpeed(steps, height, duration)
	result := weight * meanSpeed * duration.Minutes() / float64(minInH) * float64(walkingCaloriesCoefficient)
	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("некорректные данные о количестве шагов")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("некорректные данные о весе спортсмена")
	}
	if height <= 0 {
		return 0, fmt.Errorf("некорректные данные о росте спортсмена")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("некорректные данные о длительности тренировки")
	}
	meanSpeed := MeanSpeed(steps, height, duration)
	result := weight * meanSpeed * duration.Minutes() / float64(minInH)
	return result, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 ||  duration <= 0 {
		return 0
	}
	distance := Distance(steps, height)
	result := distance / duration.Hours()
	return result
}

func Distance(steps int, height float64) float64 {
	result := height * float64(stepLengthCoefficient) * float64(steps) / float64(mInKm)
	return result
}
