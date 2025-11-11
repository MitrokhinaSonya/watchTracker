package daysteps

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

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")

	if len(parts) != 2 {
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
	ds.Steps = steps

	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		log.Println("Ошибка: некорректная продолжительность")
		return errors.New("не удалось преобразовать строку")
	}
	if duration <= 0 {
		log.Println("Ошибка: некорректная продолжительность")
		return errors.New("некорректная продолжительность")
	}
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	dist := spentenergy.Distance(ds.Steps, ds.Height)

	walkCal, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		log.Println("Ошибка: сбой в расчётах")
		return "", errors.New("сбой в расчётах")
	}

	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, dist, walkCal)
	return result, nil
}
