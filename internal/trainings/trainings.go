package trainings

import (
	"errors"
	"fmt"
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
	data := strings.Split(datastring, ",")
	if len(data) != 3 {
		return errors.New("некорректное количество входных параметров")
	}

	steps, err := strconv.Atoi(data[0])

	if err != nil {
		return fmt.Errorf("ошибка преобразования данных: %w", err)
	}
	if steps <= 0 {
		return errors.New("количество шагов не может быть отрицательным или равняться нулю")
	}
	t.Steps = steps

	t.TrainingType = data[1]

	duration, err := time.ParseDuration(data[2])
	if err != nil {
		return fmt.Errorf("ошибка преобразования данных: %w", err)
	}
	if duration <= 0 {
		return errors.New("продолжительность тренировки не может быть отрицательной или равняться нулю")
	}
	t.Duration = duration
	return
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	switch t.TrainingType {
	case "Ходьба":
		walkingKal, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("ошибка подсчета: %w", err)
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			t.TrainingType, t.Duration.Hours(), distance, meanSpeed, walkingKal), nil

	case "Бег":
		runningKal, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("ошибка подсчета: %w", err)
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			t.TrainingType, t.Duration.Hours(), distance, meanSpeed, runningKal), nil

	default:
		return "", errors.New("неизвестный тип тренировки")

	}

}
