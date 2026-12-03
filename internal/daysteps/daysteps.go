package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	personaldata.Personal
	Steps    int
	Duration time.Duration
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	data := strings.Split(datastring, ",")
	if len(data) != 2 {
		return errors.New("некорректное количество входных параметров")
	}
	steps, err := strconv.Atoi(data[0])
	if err != nil {
		return fmt.Errorf("ошибка преобразования данных: %w", err)
	}

	if steps <= 0 {
		return errors.New("количество шагов не может быть отрицательным или равняться нулю")
	}
	ds.Steps = steps

	duration, err := time.ParseDuration(data[1])
	if err != nil {
		return fmt.Errorf("ошибка преобразования данных: %w", err)
	}
	if duration <= 0 {
		return errors.New("продолжительность прогулки не может быть отрицательной или равняться нулю")
	}
	ds.Duration = duration
	return
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	spentKal, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("ошибка подсчета: %w", err)
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, spentKal), nil
}
