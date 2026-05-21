package events

import (
	"fmt"
	"time"

	"github.com/Oliwatcher56/calendar-v-0.1.0/reminder"
	"github.com/Oliwatcher56/calendar-v-0.1.0/validation"
	"github.com/araddon/dateparse"
	"github.com/google/uuid"
)

type Event struct {
	ID       string             `json:"id"`
	Title    string             `json:"title"`
	StartAt  time.Time          `json:"start_at"`
	Priority Priority           `json:"priority"`
	Reminder *reminder.Reminder `json:"reminder,omitempty"`
}

func getNextID() string {
	return uuid.New().String()
}

func NewEvent(title, date string, priority Priority) (*Event, error) {
	t, err := validateEventData(title, date, priority)

	if err != nil {
		return nil, err
	}

	return &Event{
		ID:       getNextID(),
		Title:    title,
		StartAt:  t,
		Priority: priority,
	}, nil
}

func (e *Event) Update(title, date string, priority Priority) error {
	t, err := validateEventData(title, date, priority)

	if err != nil {
		return err
	}

	e.Title = title
	e.StartAt = t
	e.Priority = priority

	return nil
}

func (e *Event) AddReminder(message, at string, notify func(string)) error {
	currentReminder, err := reminder.NewReminder(message, at, notify)
	if err != nil {
		return fmt.Errorf("can't add reminder to event: %w", err)
	}
	e.StopReminder()
	e.Reminder = currentReminder
	return nil

}

func validateEventData(title, date string, priority Priority) (time.Time, error) {
	if !validation.IsValidTitle(title) {
		return time.Time{}, validation.ErrInvalidTitle
	}

	t, err := dateparse.ParseLocal(date)
	if err != nil {
		return time.Time{}, err
	}

	if err := priority.Validate(); err != nil {
		return time.Time{}, err
	}

	return t, nil

}

func (e *Event) RemoveReminder() {
	if e.Reminder != nil {
		e.StopReminder()
		e.Reminder = nil
	}
}

func (e *Event) StopReminder() {
	if e.Reminder != nil {
		e.Reminder.Stop()
	}
}
