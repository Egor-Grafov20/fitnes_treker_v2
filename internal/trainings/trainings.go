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

// Training структура с данными о тренировке
type Training struct {
	personaldata.Personal
	Steps        int
	TrainingType string
	Duration     time.Duration
}

// Parse метод парсинга строки с данными о тренировке
func (t *Training) Parse(datastring string) (err error) {
	partsTraining := strings.Split(datastring, ",")
	if len(partsTraining) != 3 {
		return errors.New("Не верное количество данныйх!")
	}
	steps, err := strconv.Atoi(partsTraining[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("Не верное количество данныйх!")
	}
	t.Steps = steps
	t.TrainingType = partsTraining[1]
	duration, err := time.ParseDuration(partsTraining[2])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errors.New("Не верное количество данныйх!")
	}
	t.Duration = duration
	return nil
}

// ActionInfo метод возвращает строку с данными о тренировке
func (t Training) ActionInfo() (string, error) {

	switch t.TrainingType {
	case "Бег":
		trainingType := "Бег"
		distance := spentenergy.Distance(t.Steps, t.Height)
		meeanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
		spentCalories, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf(
			"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			trainingType, t.Duration.Hours(), distance, meeanSpeed, spentCalories,
		), nil
	case "Ходьба":
		trainingType := "Ходьба"
		distance := spentenergy.Distance(t.Steps, t.Height)
		meeanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
		spentCalories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf(
			"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			trainingType, t.Duration.Hours(), distance, meeanSpeed, spentCalories,
		), nil
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

}
