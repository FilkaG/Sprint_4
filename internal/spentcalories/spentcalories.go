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
	//lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	//парсинг строки
	splitString := strings.Split(data, ",")
	if len(splitString) != 3 {
		return 0, "", 0, errors.New("Неправильные полученные данные")
	}

	//парсинг данных о количестве шагов
	steps, err := strconv.Atoi(splitString[0])
	if err != nil {
		return 0, "", 0, err
	}
	if steps <= 0 {
		return 0, "", 0, errors.New("Некорректное количество шагов")
	}

	//парсинг продолжительности
	timeActiv, err := time.ParseDuration(splitString[2])
	if err != nil {
		return 0, "", 0, err
	}
	if timeActiv <= 0 {
		return 0, "", 0, errors.New("Некорректное количество шагов")
	}
	return steps, splitString[1], timeActiv, nil
}

func distance(steps int, height float64) float64 {
	stepLen := stepLengthCoefficient * height
	return (float64(steps) * stepLen) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	//проверка времени
	if duration <= 0 {
		return 0
	}
	//проверка количества шагов
	if steps <= 0 {
		return 0
	}
	//нахождение дистанции
	dist := distance(steps, height)
	return dist / duration.Hours()
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	//проверка параметров
	if duration <= 0 {
		return 0, errors.New("Нулевая или отрицательная продолжительность активности")
	}
	//проверка количества шагов
	if steps <= 0 {
		return 0, errors.New("Неправильное количество шагов")
	}
	//проверка веса
	if weight <= 0 {
		return 0, errors.New("Неправильный вес")
	}
	speed := meanSpeed(steps, height, duration)
	return (weight * speed * duration.Minutes()) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	//проверка времени
	if duration <= 0 {
		return 0, errors.New("Нулевая или отрицательная продолжительность активности")
	}
	//проверка количества шагов
	if steps <= 0 {
		return 0, errors.New("Неправильное количество шагов")
	}
	//проверка веса
	if weight <= 0 {
		return 0, errors.New("Неправильный вес")
	}
	//проверка роста
	if height <= 0 {
		return 0, errors.New("Неправильный рост")
	}

	//расчет скорости
	speed := meanSpeed(steps, height, duration)
	return (walkingCaloriesCoefficient * weight * speed * duration.Minutes()) / minInH, nil

}

func TrainingInfo(data string, weight, height float64) (string, error) {
	//проверка веса
	if weight <= 0 {
		return "", errors.New("Неправильный вес")
	}
	//проверка роста
	if height <= 0 {
		return "", errors.New("Неправильный рост")
	}
	//парсинг данных и проверка
	steps, traningType, timeActiv, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	//получение остальных данных
	dist := distance(steps, height)
	speed := meanSpeed(steps, height, timeActiv)

	//расчет калорий и вывод данных

	switch traningType {
	case "Ходьба":
		calories, err := WalkingSpentCalories(steps, weight, height, timeActiv)
		if err != nil {
			return "", err
		} else {
			return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", traningType, timeActiv.Hours(), dist, speed, calories), nil
		}
	case "Бег":
		calories, err := RunningSpentCalories(steps, weight, height, timeActiv)
		if err != nil {
			return "", err
		} else {
			return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", traningType, timeActiv.Hours(), dist, speed, calories), nil
		}
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

}
