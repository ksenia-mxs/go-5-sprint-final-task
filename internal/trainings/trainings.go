package trainings

import (
	"fmt"
	"time"
	"strings"
	"strconv"
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps int
	TrainingType string
	Duration time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
		
	data := strings.Split(datastring, ",")
	if len(data) != 3 {
		return fmt.Errorf("некорректные данные о тренировке")
	}

	steps, err := strconv.Atoi(data[0])
	if err != nil {
		return fmt.Errorf("некорректные данные о шагах")
	}
	if steps <= 0 {
		return fmt.Errorf("некорректные данные о шагах")
	}
	t.Steps = steps

	t.TrainingType = data[1]

	duration, err := time.ParseDuration(data[2])
	if err != nil {
		return fmt.Errorf("некорректные данные о длительности тренировки")
	}
	if duration <= 0 {
		return fmt.Errorf("некорректные данные о длительности тренировки")
	}
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {

	distance := spentenergy.Distance(t.Steps, t.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	switch t.TrainingType {
	case "Бег":
		{
			calories, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
			if err != nil {
				return "", err
			}
			result := fmt.Sprintf(
				"Тип тренировки: %s\n"+
					"Длительность: %.2f ч.\n"+
					"Дистанция: %.2f км.\n"+
					"Скорость: %.2f км/ч\n"+
					"Сожгли калорий: %.2f\n",
				t.TrainingType, t.Duration.Hours(), distance, meanSpeed, calories,
			)
			return result, nil
		}

	case "Ходьба":
		{
			calories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
			if err != nil {
				return "", err
			}
			result := fmt.Sprintf(
				"Тип тренировки: %s\n"+
					"Длительность: %.2f ч.\n"+
					"Дистанция: %.2f км.\n"+
					"Скорость: %.2f км/ч\n"+
					"Сожгли калорий: %.2f\n",
				t.TrainingType, t.Duration.Hours(), distance, meanSpeed, calories,
			)
			return result, nil
		}

	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
}
