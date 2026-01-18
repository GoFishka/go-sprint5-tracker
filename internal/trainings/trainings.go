package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	// TODO: добавить поля
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

// Parse разбирает строку с данными тренировки и заполняет поля структуры Training. Возвращает ошибку в случае некорректных данных.
// datastring - строка с данными тренировки в формате "шаги,тип тренировки,продолжительность".
func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	arData := strings.Split(datastring, ",")
	if len(arData) != 3 {
		return fmt.Errorf("Неверное количество параметров: %d", len(arData))
	}

	steps, err := strconv.Atoi(arData[0])

	if err != nil {
		return fmt.Errorf("Ошибка в количестве шагов: %w", err)
	}

	if steps < 1 {
		return fmt.Errorf("Ошибка в количестве шагов: %d", steps)
	}

	t.Steps = steps

	t.TrainingType = arData[1]

	duration, err := time.ParseDuration(arData[2])
	if err != nil {
		return fmt.Errorf("Ошибка в продолжительности: %w", err)
	}

	if duration <= 0 {
		return fmt.Errorf("Ошибка в продолжительности: %s", arData[2])
	}

	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию

	distance := spentenergy.Distance(t.Steps, t.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var calories float64
	var err error

	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	info := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		distance,
		meanSpeed,
		calories,
	)

	return info, nil
}
