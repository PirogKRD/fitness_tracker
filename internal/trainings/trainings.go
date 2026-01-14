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
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return errors.New("incorrect number of parameters")
	}
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("invalid steps format %w", err)
	}
	if steps <= 0 {
		return errors.New("steps must be positive")
	}
	t.Steps = steps

	t.TrainingType = parts[1]

	parsDurat, err := time.ParseDuration(parts[2])
	if err != nil {
		return fmt.Errorf("invalid time format %w", err)
	}
	if parsDurat <= 0 {
		return errors.New("duration must be positive")
	}
	t.Duration = parsDurat

	return nil
}

func (t Training) ActionInfo() (string, error) {
	if t.Steps <= 0 {
		return "", errors.New("invalid steps format")
	}
	if t.Duration <= 0 {
		return "", errors.New("invalid time")
	}
	if t.Height <= 0 || t.Weight <= 0 {
		return "", errors.New("invalid prsonal data")
	}

	dist := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var (
		calories float64
		err      error
	)

	switch strings.ToLower(t.TrainingType) {
	case "бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errors.New("invalid type training")
	}
	if err != nil {
		return "", err
	}

	info := fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,
		(t.Duration).Hours(),
		dist,
		speed,
		calories,
	)

	return info, nil
}
