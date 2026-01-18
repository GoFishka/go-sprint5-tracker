package spentenergy

import (
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

// WalkingSpentCalories вычисляет количество сожженных калорий при ходьбе.
// steps - количество шагов, weight - вес в килограммах,
// height - рост в метрах, duration - продолжительность ходьбы.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps < 1 {
		return 0, fmt.Errorf("Ошибка в количестве шагов: %d", steps)
	}

	if weight <= 0 {
		return 0, fmt.Errorf("Ошибка в весе: %v", weight)
	}

	if height <= 0 {
		return 0, fmt.Errorf("Ошибка в росте: %v", height)
	}

	if duration <= 0 {
		return 0, fmt.Errorf("Ошибка в продолжительности: %v", duration)
	}
	// Вычисляем среднюю скорость в км/ч.
	meanSpeed := MeanSpeed(steps, height, duration)

	return (weight * meanSpeed * duration.Minutes()) * walkingCaloriesCoefficient / minInH, nil
}

// RunningSpentCalories вычисляет количество сожженных калорий при беге.
// steps - количество шагов, weight - вес в килограммах,
// height - рост в метрах, duration - продолжительность бега.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps < 1 {
		return 0, fmt.Errorf("Ошибка в количестве шагов: %d", steps)
	}

	if weight <= 0 {
		return 0, fmt.Errorf("Ошибка в весе: %v", weight)
	}

	if height <= 0 {
		return 0, fmt.Errorf("Ошибка в росте: %v", height)
	}

	if duration <= 0 {
		return 0, fmt.Errorf("Ошибка в продолжительности: %v", duration)
	}
	// Вычисляем среднюю скорость в км/ч.
	meanSpeed := MeanSpeed(steps, height, duration)

	return (weight * meanSpeed * duration.Minutes()) / minInH, nil
}

// MeanSpeed вычисляет среднюю скорость в километрах в час.
// steps - количество шагов, height - рост пользователя в метрах, duration - продолжительность активности.
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if steps < 1 || duration <= 0 {
		return 0
	}

	distance := Distance(steps, height)
	hours := duration.Hours()

	return distance / hours
}

// Distance вычисляет дистанцию в километрах по количеству шагов и росту пользователя в метрах.
func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	return height * stepLengthCoefficient * float64(steps) / mInKm
}
