package spentenergy

import (
	"errors"
	"log"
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
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		log.Println("Ошибка: переданы некорректные данные")
		return 0, errors.New("переданы некорректные данные")
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	spentCal := (weight * meanSpeed * durationInMinutes) / minInH

	return spentCal * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		log.Println("Ошибка: переданы некорректные данные")
		return 0, errors.New("переданы некорректные данные")
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	spentCal := (weight * meanSpeed * durationInMinutes) / minInH

	return spentCal, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 || duration <= 0 {
		return 0
	}

	dist := Distance(steps, height)
	meanSpeed := dist / duration.Hours()

	return meanSpeed
}

func Distance(steps int, height float64) float64 {
	strideLength := height * stepLengthCoefficient
	result := float64(steps) * strideLength

	return result / mInKm
}
