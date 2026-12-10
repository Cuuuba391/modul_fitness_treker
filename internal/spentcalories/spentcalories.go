package spentcalories

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	s := strings.Split(data, ",")

	if len(s) != 3 {
		return 0, "", 0, fmt.Errorf("invalid data format: %s", data)
	}

	steps, err := strconv.Atoi(s[0])
	if err != nil {
		return 0, "", 0, fmt.Errorf("invalid steps value: %w", err)
	}
	moveType := s[1]
	duration, err := time.ParseDuration(s[2])
	if err != nil {
		return 0, "", 0, fmt.Errorf("invalid time value: %w", err)
	}
	return steps, moveType, duration, nil

}

func distance(steps int, height float64) float64 {

	lengthStep := height * stepLengthCoefficient
	dist := (float64(steps) * lengthStep) / mInKm
	return dist

}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	dist := distance(steps, height)
	return dist / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, moveType, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	var dist, speed, calories float64

	switch moveType {
	case "Бег":
		dist = distance(steps, height)
		speed = meanSpeed(steps, height, duration)
		calories, err = RunningSpentCalories(steps, weight, height, duration)
	case "Ходьба":
		dist = distance(steps, height)
		speed = meanSpeed(steps, height, duration)
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
	if err != nil {
		log.Println(err)
		return "", err
	}

	result := fmt.Sprintf("Тип тренировки: %s\n Длительность: %.2f ч.\n Дистанция: %.2f км.\n Скорость: %.2f км/ч\n Сожгли калорий: %.2f\n", moveType, duration.Hours(), dist, speed, calories)
	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("invalid steps value: %d", steps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("invalid weight value: %v", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("invalid height value: %v", height)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("invalid duration value: %v", duration)
	}

	speed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	return (weight * speed * durationInMinutes) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("invalid steps value: %d", steps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("invalid weight value: %v", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("invalid height value: %v", height)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("invalid duration value: %v", duration)
	}

	speed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	calories := (weight * speed * durationInMinutes) / minInH
	return calories * walkingCaloriesCoefficient, nil
}
