package calendar

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Oliwatcher56/calendar-v-0.1.0/events"
	"github.com/Oliwatcher56/calendar-v-0.1.0/storage"
)

var errEventNotFound = errors.New("событие не найдено")

type Calendar struct {
	calendarEvents map[string]*events.Event
	Notification   chan string
	storage        storage.Store
}

func NewCalendar(s storage.Store) *Calendar {
	return &Calendar{
		calendarEvents: make(map[string]*events.Event),
		storage:        s,
		Notification:   make(chan string),
	}
}

func (c *Calendar) AddEvent(title, date string, priority events.Priority) (*events.Event, error) {
	event, err := events.NewEvent(title, date, priority)

	if err != nil {
		return nil, err
	}

	c.calendarEvents[event.ID] = event

	return event, nil
}

func (c *Calendar) GetEvents() map[string]*events.Event {

	return c.calendarEvents
}

func (c *Calendar) RemoveEvent(id string) error {
	calendarEvent, ok := c.calendarEvents[id]
	if !ok {
		return errEventNotFound
	}

	calendarEvent.StopReminder()
	delete(c.calendarEvents, id)

	return nil
}

func (c *Calendar) EditEvent(id, title, date string, priority events.Priority) (*events.Event, error) {

	event, exists := c.calendarEvents[id]

	if !exists {
		return nil, errEventNotFound
	}

	if err := event.Update(title, date, priority); err != nil {
		return nil, err
	}

	return event, nil

}

func (c *Calendar) Save() error {
	data, err := json.MarshalIndent(c.calendarEvents, "", "  ")

	if err != nil {
		return err
	}

	return c.storage.Save(data)

}

func (c *Calendar) Load() error {
	data, err := c.storage.Load()

	if err != nil {
		return err
	}

	err = json.Unmarshal(data, &c.calendarEvents)

	if err != nil {
		return err
	}

	c.RestoreReminders()

	return nil

}

func (c *Calendar) SetEventReminder(id, message, at string) error {
	event, ok := c.calendarEvents[id]
	if !ok {
		return fmt.Errorf("set event reminder failed: %w", errEventNotFound)
	}
	if err := event.AddReminder(message, at, c.Notify); err != nil {
		return fmt.Errorf("set event reminder failed: %w", err)
	}
	return nil

}

func (c *Calendar) RemoveEventReminder(id string) error {
	event, ok := c.calendarEvents[id]
	if !ok {
		return errEventNotFound
	}

	event.StopReminder()
	event.RemoveReminder()
	return nil
}

func (c *Calendar) StopEventReminder(id string) error {
	event, ok := c.calendarEvents[id]
	if !ok {
		return errEventNotFound
	}

	event.StopReminder()
	return nil
}

func (c *Calendar) RestoreReminders() {
	for _, calendarEvent := range c.calendarEvents {
		if calendarEvent.Reminder == nil || calendarEvent.Reminder.Sent == true {
			continue
		}
		calendarEvent.Reminder.SetNotify(c.Notify)
		calendarEvent.Reminder.Start()
	}
}

func (c *Calendar) Notify(msg string) {
	c.Notification <- msg
}

func (c *Calendar) CloseNotify() {
	close(c.Notification)
}
