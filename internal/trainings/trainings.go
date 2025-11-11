package trainings

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")

	if len(parts) != 3 {
		log.Println("Ошибка: переданы некорректные данные")
		return errors.New("переданы некорректные данные")
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		log.Println("Ошибка: некорректные данные")
		return errors.New("не удалось преобразовать строку")
	}
	if steps <= 0 {
		log.Println("Ошибка: количество шагов меньше или равна нулю")
		return errors.New("количество шагов меньше или равна нулю")
	}
	t.Steps = steps

	t.TrainingType = parts[1]

	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		log.Println("Ошибка: некорректная продолжительность")
		return errors.New("не удалось преобразовать строку")
	}
	if duration <= 0 {
		log.Println("Ошибка: некорректная продолжительность")
		return errors.New("некорректная продолжительность")
	}
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	dist := spentenergy.Distance(t.Steps, t.Height)

	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	switch t.TrainingType {
	case "Бег":
		runCal, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)

		if err != nil {
			log.Println("Ошибка: сбой в расчётах")
			return "", errors.New("сбой в расчётах")
		}

		result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), dist, meanSpeed, runCal)
		return result, nil
	case "Ходьба":
		walkCal, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)

		if err != nil {
			log.Println("Ошибка: сбой в расчётах")
			return "", errors.New("сбой в расчётах")
		}

		result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), dist, meanSpeed, walkCal)
		return result, nil
	}

	return "", errors.New("неизвестный тип тренировки")
}
