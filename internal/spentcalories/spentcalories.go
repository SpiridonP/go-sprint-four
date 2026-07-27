package spentcalories

import (
	"errors"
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

	dataParts := strings.Split(data, ",")

	//Длина dataParts должна быть равна трем
	if len(dataParts) != 3 {
		return 0, "", 0, errors.New("Неправильное количество данных. Ожидается: Шаги, Вид активности, Продолжительность активности")
	}

	strStepsCount := dataParts[0]
	stepsCount, err := strconv.Atoi(strStepsCount)

	if err != nil {
		return 0, "", 0, errors.New("Некорректные данные для шагов")
	}

	if stepsCount <= 0 {
		return 0, "", 0, errors.New("Количество шагов должно быть больше нуля")
	}

	activity := dataParts[1]

	strDuration := dataParts[2]
	duration, err := time.ParseDuration(strDuration)

	if err != nil {
		return 0, "", 0, errors.New("Некорректные данные для продолжительности активности")
	}

	if duration <= 0 {
		return 0, "", 0, errors.New("Продолжительность активности должна быть больше нуля")
	}

	return stepsCount, activity, duration, nil

}

func distance(steps int, height float64) float64 {

	lenSteps := height * stepLengthCoefficient

	allDistanse := float64(steps) * lenSteps

	return allDistanse / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {

	if duration <= 0 {
		return 0
	}

	hours := duration.Hours()

	if hours == 0 {
		return 0
	}

	distance := distance(steps, height)

	averageSpeed := distance / hours

	return averageSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {

	// Получаем данные из функции parseTraining()
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	var dist float64
	var avSpeed float64
	var calories float64


	// Считаем Дистанцию, среднбб скорость и калории для каждого вида тренировок
	switch activity {
	case "Бег":
		dist = distance(steps, height)
		avSpeed = meanSpeed(steps, height, duration)
		cal, err := RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		calories = cal

	case "Ходьба":
		dist = distance(steps, height)
		avSpeed = meanSpeed(steps, height, duration)
		cal, err := WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		calories = cal

	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	result := fmt.Sprintf(
		"Тип тренировки: %s\n Длительность: %.2f ч.\n Дистанция: %.2f км.\n Скорость: %.2f км/ч\n Сожгли калорий: %.2f\n",
		activity,
		duration.Hours(),
		dist,
		avSpeed,
		calories,
	)

	return result, nil

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 {
		return 0, errors.New("количество шагов не может быть отрицательным или равным нулю")
	}
	if weight <= 0 {
		return 0, errors.New("вес не может быть отрицательным или равным нулю")
	}
	if height <= 0 {
		return 0, errors.New("высота не может быть отрицательной или равной нулю")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность не может быть отрицательной или равной нулю")
	}

	//Получаем среднюю скорость с помощью функции meanSpeed()

	avSpeed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	calories := (weight * avSpeed * durationInMinutes) / minInH

	return calories, nil

}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 {
		return 0, errors.New("количество шагов не может быть отрицательным или равным нулю")
	}
	if weight <= 0 {
		return 0, errors.New("вес не может быть отрицательным или равным нулю")
	}
	if height <= 0 {
		return 0, errors.New("высота не может быть отрицательной или равной нулю")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность не может быть отрицательной или равной нулю")
	}

	//Получаем среднюю скоростьс помощью функции meanSpeed()
	avSpeed := meanSpeed(steps, height, duration)

	durationInMinutes := duration.Minutes()

	calories := (weight * avSpeed * durationInMinutes) / minInH

	walkKalories := calories * walkingCaloriesCoefficient

	return walkKalories, nil
}
