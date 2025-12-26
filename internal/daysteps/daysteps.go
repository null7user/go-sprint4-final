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

// parsePackage разбирает строку с данными о прогулке в формате "шаги,длительность".
// Функция возвращает количество шагов, продолжительность прогулки и ошибку,
// если данные имеют неверный формат или не могут быть преобразованы.
func parsePackage(data string) (int, time.Duration, error) {
	// Разделяем входную строку на слайс по запятой
	parts := strings.Split(data, ",")

	// Проверяем, что в строке есть ровно два элемента: шаги и длительность
	if len(parts) != 2 {
		return 0, 0, errors.New("неверный формат данных")
	}

	// Преобразуем количество шагов из строки в тип int
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, err
	}

	// Проверяем, что количество шагов больше нуля
	if steps <= 0 {
		return 0, 0, errors.New("количество шагов должно быть больше нуля")
	}

	// Преобразуем длительность прогулки в time.Duration
	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return 0, 0, err
	}

	// Проверяем, что продолжительность больше нуля
	if duration <= 0 {
		return 0, 0, errors.New("неверная продолжительность прогулки")
	}

	// Возвращаем корректные данные
	return steps, duration, nil
}

// DayActionInfo обрабатывает данные о дневной активности пользователя.
// Функция принимает строку с данными о прогулке, вес и рост пользователя,
// вычисляет дистанцию и количество потраченных калорий и возвращает
// отформатированную строку с результатами.
func DayActionInfo(data string, weight, height float64) string {
	// Получаем количество шагов и продолжительность прогулки
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}

	// Проверяем, что количество шагов больше нуля
	if steps <= 0 {
		return ""
	}

	// Вычисляем дистанцию в метрах и переводим в километры
	distanceKm := float64(steps) * stepLength / mInKm

	// Вычисляем количество калорий и обрабатываем возможную ошибку
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Println(err)
		return ""
	}

	// Формируем строку результата
	result := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps,
		distanceKm,
		calories,
	)

	return result
}
