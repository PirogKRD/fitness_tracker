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
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return errors.New("incorrect number of parameters")
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("invalid steps format: %w", err)
	}
	if steps <= 0 {
		return errors.New("steps must be positive")
	}
	ds.Steps = steps

	durStr := parts[1]
	dur, err := time.ParseDuration(durStr)
	if err != nil {
		return fmt.Errorf("invalid time format: %w", err)
	}
	if dur <= 0 {
		return errors.New("duration must be positive")
	}
	ds.Duration = dur

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	if ds.Steps <= 0 {
		return "", errors.New("invalid steps format")
	}
	if ds.Duration <= 0 {
		return "", errors.New("invalid time")
	}
	if ds.Personal.Height <= 0 || ds.Personal.Weight <= 0 {
		return "", errors.New("invalid prsonal data")
	}

	dist := spentenergy.Distance(ds.Steps, ds.Personal.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	info := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps,
		dist,
		calories,
	)
	return info, nil
}
