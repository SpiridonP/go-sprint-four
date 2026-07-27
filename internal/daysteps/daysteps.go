package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	// Разбиваем строку на части по пробелам
	dataParts := strings.Split(data, ",")

	//Проверяем, чтобы длина слайса была равна 2
	if len(dataParts) != 2 {
		return 0, 0, errors.New("Неправильное количество данных. Ожидается: Шаги, Время прогулки")
	}

	stepsText := dataParts[0]
	durationText := dataParts[1]

	// Конвертация шагов в int
	steps, err := strconv.Atoi(stepsText)
	if err != nil {
		// Добавляем контекст: что именно не получилось распарсить
		return 0, 0, errors.New("не удалось получить количество шагов")
	}

	if steps <= 0 {
		return 0, 0, errors.New("Количество шагов должно быть больше нуля")
	}

	// Конвертация duration в time.Duration
	duration, err := time.ParseDuration(durationText)
	if err != nil {
		return 0, 0, fmt.Errorf("не удалось получить длительность: %v", err)
	}

	if duration <=0 {
		return 0, 0, errors.New("Длительность не можен быть меньше или равна нулю")
	}

	// Всё успешно — возвращаем данные
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {

	//Разбиваем строку на части по пробелам используя parsePackage()
	steps, duration, err := parsePackage(data)

	if err != nil {
		log.Println(err)
		return ""
	}

	if steps <= 0 {
		return ""
	}

	distance := float64(steps) * stepLength
	distanceKm := distance / float64(mInKm)

	// Используем функцию WalkingSpentCalories из пакета spentcalories для вычисления калорий

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Println(err)
		return ""
	}

	return fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps,
		distanceKm,
		calories,
	)

}
