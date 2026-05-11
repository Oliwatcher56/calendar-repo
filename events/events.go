package events

import (
	"errors"
	"time"

	"github.com/araddon/dateparse"
)

type Event struct {
	Title   string
	StartAt time.Time
}

func NewEvent(title, date string) (Event, error) {
	t, err := dateparse.ParseAny(date)
	if err != nil {
		return Event{}, errors.New("неподходящий формат даты")
	}

	return Event{
		Title:   title,
		StartAt: t,
	}, nil
}
