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

// DaySteps структура данных о дневных прогулках
type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

// Parse метод парсит строку с данными формата "678,0h50m"
func (ds *DaySteps) Parse(datastring string) (err error) {
	partDaySteps := strings.Split(datastring, ",")
	if len(partDaySteps) != 2 {
		return errors.New("Не верное количество данныйх!")
	}
	steps, err := strconv.Atoi(partDaySteps[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("Не верное количество данныйх!")
	}
	ds.Steps = steps
	duration, err := time.ParseDuration(partDaySteps[1])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errors.New("Не верное количество данныйх!")
	}
	ds.Duration = duration
	return nil
}

// ActionInfo метод возвращает форматированную строку с данными о прогулке
func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	spentCalories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, distance, spentCalories,
	), nil
}
