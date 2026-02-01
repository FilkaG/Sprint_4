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

	//разделение входящей строки данных и проверка их правильности
	splitString := strings.Split(data, ",")
	if len(splitString) != 2 {
		return 0, 0, errors.New("Неправильные переданные данные")
	}

	//парсинг данных о количестве шагов
	steps, err := strconv.Atoi(splitString[0])
	if err != nil {
		return 0, 0, errors.New("Некорректные данные")
	}
	if steps <= 0 {
		return 0, 0, errors.New("Некорректное количество шагов")
	}
	//парсинг времени ходьбы
	timeWalk, err := time.ParseDuration(splitString[1])
	if err != nil {
		return 0, 0, errors.New("Некорректные данные")
	}
	if timeWalk <= 0 {
		return 0, 0, errors.New("Некорректное количество шагов")
	}

	return steps, timeWalk, nil
}

func DayActionInfo(data string, weight, height float64) string {

	//парсинг строки с данными о прогулке
	steps, timeWalk, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}

	//определение дистанции
	distanse := float64(steps) * stepLength / mInKm

	//определение количества каллорий
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, timeWalk)

	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distanse, calories)
	return result
}
