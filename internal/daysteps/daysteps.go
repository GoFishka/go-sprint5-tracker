package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	// TODO: добавить поля
	Steps                 int           // количество шагов
	Duration              time.Duration // длительность прогулки
	personaldata.Personal               // персональные данные
}

// Parse разбирает строку с данными прогулки и заполняет поля структуры DaySteps. Возвращает ошибку в случае некорректных данных.
// datastring - строка с данными прогулки в формате "шаги,продолжительность".
func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	arData := strings.Split(datastring, ",")
	if len(arData) != 2 {
		return fmt.Errorf("Неверное количество параметров: %d", len(arData))
	}

	steps, err := strconv.Atoi(arData[0])

	if err != nil {
		return fmt.Errorf("Ошибка в количестве шагов: %w", err)
	}

	if steps < 1 {
		return fmt.Errorf("Ошибка в количестве шагов: %d", steps)
	}

	ds.Steps = steps

	duration, err := time.ParseDuration(arData[1])
	if err != nil {
		return fmt.Errorf("Ошибка в продолжительности: %w", err)
	}

	if duration <= 0 {
		return fmt.Errorf("Ошибка в продолжительности: %s", arData[1])
	}

	ds.Duration = duration

	return nil
}

// ActionInfo возвращает информацию о прогулке в виде строки и ошибку в случае некорректных данных.
// Формат возвращаемой строки:
// "Количество шагов: <шаги>.
// Дистанция составила <дистанция> км.
// Вы сожгли <калории> ккал."
func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(ds.Steps, ds.Personal.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)

	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %0.2f км.\nВы сожгли %0.2f ккал.\n", ds.Steps, distance, calories), nil
}
