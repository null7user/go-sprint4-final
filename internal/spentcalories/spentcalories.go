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

// parseTraining разбирает строку с данными о тренировке в формате
// "шаги,вид активности,длительность".
// Функция возвращает количество шагов, вид активности,
// продолжительность тренировки и ошибку, если парсинг не удался.
func parseTraining(data string) (int, string, time.Duration, error) {
	// Разделяем входную строку на слайс по запятой
	parts := strings.Split(data, ",")

	// Проверяем, что в строке три элемента: шаги, активность и длительность
	if len(parts) != 3 {
		return 0, "", 0, errors.New("неверный формат данных")
	}

	// Преобразуем количество шагов из строки в int
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", 0, err
	}

	// Проверка количества шагов
	if steps <= 0 {
		return 0, "", 0, errors.New("неверное количество шагов")
	}

	// Получаем вид активности
	activity := parts[1]

	// Преобразуем длительность тренировки в time.Duration
	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return 0, "", 0, err
	}

	// Проверка продолжительности
	if duration <= 0 {
		return 0, "", 0, errors.New("неверная продолжительность активности")
	}

	// Возвращаем корректные данные
	return steps, activity, duration, nil
}

// distance вычисляет пройденную дистанцию в километрах.
// Функция принимает количество шагов и рост пользователя в метрах
// и возвращает дистанцию в километрах.
func distance(steps int, height float64) float64 {
	// Вычисляем длину шага на основе роста пользователя
	stepLength := height * stepLengthCoefficient

	// Вычисляем дистанцию в метрах
	distanceMeters := float64(steps) * stepLength

	// Переводим дистанцию в километры
	distanceKm := distanceMeters / mInKm

	return distanceKm
}

// meanSpeed вычисляет среднюю скорость передвижения.
// Функция принимает количество шагов, рост пользователя и продолжительность активности
// и возвращает среднюю скорость в километрах в час.
func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// Проверяем, что продолжительность активности больше нуля
	if duration <= 0 {
		return 0
	}

	// Вычисляем пройденную дистанцию в километрах
	distanceKm := distance(steps, height)

	// Переводим продолжительность в часы
	durationHours := duration.Hours()

	// Вычисляем среднюю скорость
	speed := distanceKm / durationHours

	return speed
}

// TrainingInfo обрабатывает данные о тренировке пользователя.
// Функция принимает строку с данными о тренировке, вес и рост пользователя,
// рассчитывает дистанцию, среднюю скорость и количество потраченных калорий
// и возвращает отформатированную строку с результатами либо ошибку.
func TrainingInfo(data string, weight, height float64) (string, error) {
	// Парсим входную строку с данными о тренировке
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	var (
		distanceKm float64
		speed      float64
		calories   float64
	)

	// Определяем тип тренировки и выполняем соответствующие расчёты
	switch activity {
	case "Бег":
		distanceKm = distance(steps, height)
		speed = meanSpeed(steps, height, duration)

		calories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}

	case "Ходьба":
		distanceKm = distance(steps, height)
		speed = meanSpeed(steps, height, duration)

		calories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}

	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	// Формируем строку с информацией о тренировке
	result := fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		activity,
		duration.Hours(),
		distanceKm,
		speed,
		calories,
	)

	return result, nil
}

// RunningSpentCalories вычисляет количество калорий,
// потраченных пользователем во время бега.
// Функция принимает количество шагов, вес, рост и продолжительность бега
// и возвращает количество калорий или ошибку, если входные данные некорректны.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверяем корректность входных параметров
	if steps <= 0 {
		return 0, errors.New("количество шагов должно быть больше нуля")
	}
	if weight <= 0 {
		return 0, errors.New("вес должен быть больше нуля")
	}
	if height <= 0 {
		return 0, errors.New("рост должен быть больше нуля")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть больше нуля")
	}

	// Вычисляем среднюю скорость
	meanSpeedValue := meanSpeed(steps, height, duration)

	// Переводим продолжительность в минуты
	durationMinutes := duration.Minutes()

	// Вычисляем количество потраченных калорий
	calories := (weight * meanSpeedValue * durationMinutes) / minInH

	return calories, nil
}

// WalkingSpentCalories вычисляет количество калорий,
// потраченных пользователем во время ходьбы.
// Функция принимает количество шагов, вес, рост и продолжительность ходьбы
// и возвращает количество калорий или ошибку, если входные данные некорректны.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверяем корректность входных параметров
	if steps <= 0 {
		return 0, errors.New("количество шагов должно быть больше нуля")
	}
	if weight <= 0 {
		return 0, errors.New("вес должен быть больше нуля")
	}
	if height <= 0 {
		return 0, errors.New("рост должен быть больше нуля")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть больше нуля")
	}

	// Вычисляем среднюю скорость
	meanSpeedValue := meanSpeed(steps, height, duration)

	// Переводим продолжительность в минуты
	durationMinutes := duration.Minutes()

	// Вычисляем количество калорий
	calories := (weight * meanSpeedValue * durationMinutes) / minInH

	// Применяем корректирующий коэффициент для ходьбы
	calories *= walkingCaloriesCoefficient

	return calories, nil
}
