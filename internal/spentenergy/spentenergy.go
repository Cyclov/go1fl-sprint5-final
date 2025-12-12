package spentenergy

import (
	"time"
	"errors"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	
	kkal, err := RunningSpentCalories(steps, weight, height, duration)
	return kkal * walkingCaloriesCoefficient, err 
	
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if weight   <= 0 {return 0, errors.New("data exeption: wrong weight")} 
	if height   <= 0 {return 0, errors.New("data exeption: wrong height")} 
	if steps    <= 0 {return 0, errors.New("data exeption: wrong steps")} 
	if duration <= 0 {return 0, errors.New("data exeption: wrong duration")} 

	return (weight * MeanSpeed(steps, height, duration) * duration.Minutes()) / minInH , nil

}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= time.Duration(0) {return 0}

	return Distance(steps,height)/ duration.Hours()
}

func Distance(steps int, height float64) float64 {
	return height*stepLengthCoefficient*float64(steps)/mInKm
}
