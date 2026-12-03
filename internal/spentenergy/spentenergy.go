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

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("количество шагов должно быть больше нуля")
	}

	if weight < 20 {
		return 0, errors.New("расчеты проводятся для пользователей с весом не менее 20 кг.")
	}
	if height < 1 {
		return 0, errors.New("расчеты проводятся для пользователей с ростом не менее одного метра")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность прогулки должна быть больше нуля")
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	spentCalories := ((weight * meanSpeed * duration.Minutes()) / minInH) * walkingCaloriesCoefficient
	return spentCalories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 {
		return 0, errors.New("количество шагов должно быть больше нуля")
	}

	if weight < 20 {
		return 0, errors.New("расчеты проводятся для пользователей с весом не менее 20 кг.")
	}
	if height < 1 {
		return 0, errors.New("расчеты проводятся для пользователей с ростом не менее одного метра")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность тренировки должна быть больше нуля")
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	spentCalories := (weight * meanSpeed * duration.Minutes()) / minInH
	return spentCalories, nil
}
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 || steps < 0 || height <= 0 {
		return 0
	}

	distanceKm := Distance(steps, height)
	return distanceKm / duration.Hours()
}

func Distance(steps int, height float64) float64 {

	distanceKm := (float64(steps) * (height * stepLengthCoefficient)) / mInKm
	return distanceKm

}
