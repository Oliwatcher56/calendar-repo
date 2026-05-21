package reminder

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/araddon/dateparse"
)

type Reminder struct {
	Message string
	At      time.Time
	Sent    bool
	timer   *time.Timer
	notify  func(string)
}

var ErrEmptyMsg = errors.New("пустое сообщение")
var ErrInvalidReminderTime = errors.New("невалидный формат времени")

func NewReminder(message, at string, notify func(string)) (*Reminder, error) {
	if len(strings.TrimSpace(message)) == 0 {
		return nil, fmt.Errorf("can't create reminder: %w", ErrEmptyMsg)
	}

	convertedTime, err := dateparse.ParseLocal(at)

	if err != nil {
		return nil, fmt.Errorf("can't create reminder: %w", ErrInvalidReminderTime)
	}

	r := &Reminder{
		Message: message,
		At:      convertedTime,
		notify:  notify,
	}

	r.Start()

	return r, nil
}

func (r *Reminder) Send() {
	if r.Sent {
		return
	}
	if r.notify == nil {
		return
	}
	r.notify(r.Message)
	r.Sent = true
}

func (r *Reminder) Start() {

	if r.timer != nil {
		return
	}

	until := time.Until(r.At)

	r.timer = time.AfterFunc(until, r.Send)
}

func (r *Reminder) Stop() {
	if r.timer != nil {
		r.timer.Stop()
		r.timer = nil
	}
}

func (r *Reminder) SetNotify(callback func(string)) {
	r.notify = callback
}
