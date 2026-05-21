package cmd

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/Oliwatcher56/calendar-v-0.1.0/calendar"
	"github.com/Oliwatcher56/calendar-v-0.1.0/events"
	"github.com/Oliwatcher56/calendar-v-0.1.0/reminder"
	"github.com/c-bata/go-prompt"
	"github.com/google/shlex"
)

type Cmd struct {
	calendar *calendar.Calendar
	*CommandLog
}

func NewCmd(c *calendar.Calendar, l *CommandLog) *Cmd {
	return &Cmd{
		calendar:   c,
		CommandLog: l,
	}
}

var EmptyList = "список пуст"

func (c *Cmd) executor(input string) {
	input = strings.TrimSpace(input)
	if input == "" {
		return
	}

	c.AddLog(input)

	parts, err := shlex.Split(input)
	if err != nil {
		c.PrintLog(err.Error())
		return
	}

	cmd := strings.ToLower(parts[0])

	switch cmd {
	case "add":
		if len(parts) != 4 {
			c.PrintLog(msgFormatAdd)
			return
		}

		title := parts[1]
		date := parts[2]
		priority := events.Priority(parts[3])

		_, err := c.calendar.AddEvent(title, date, priority)
		if err != nil {
			c.PrintLog(err.Error())
		} else {
			c.PrintLog(fmt.Sprintf(msgEventAdded, title))
		}
	case "update":
		if len(parts) != 5 {
			c.PrintLog(msgFormatUpdate)
			return
		}

		id := parts[1]
		newTitle := parts[2]
		newDate := parts[3]
		newPriority := events.Priority(parts[4])

		_, err := c.calendar.EditEvent(id, newTitle, newDate, newPriority)
		if err != nil {
			c.PrintLog(err.Error())
		} else {
			c.PrintLog(fmt.Sprintf(msgEventUpdated, id))
		}
	case "remove":
		if len(parts) != 2 {
			c.PrintLog(msgFormatRemove)
			return
		}

		id := parts[1]
		if err := c.calendar.RemoveEvent(id); err != nil {
			c.PrintLog(err.Error())
		} else {
			c.PrintLog(fmt.Sprintf(msgEventRemoved, id))
		}
	case "set_reminder":
		if len(parts) != 4 {
			c.PrintLog(msgFormatSetReminder)
			return
		}

		id := parts[1]
		message := parts[2]
		at := parts[3]

		if err := c.calendar.SetEventReminder(id, message, at); err != nil {
			if errors.Is(err, reminder.ErrEmptyMsg) {
				c.PrintLog("Сообщение напоминания не может быть пустым")
				return
			}

			if errors.Is(err, reminder.ErrInvalidReminderTime) {
				c.PrintLog("Неверный формат времени напоминания")
				return
			}

			c.PrintLog(err.Error())
			return
		}
		c.PrintLog(fmt.Sprintf(msgReminderAdded, message, id))
	case "remove_reminder":
		if len(parts) != 2 {
			c.PrintLog(msgFormatRemoveReminder)
			return
		}

		id := parts[1]

		if err := c.calendar.RemoveEventReminder(id); err != nil {
			c.PrintLog(err.Error())
		} else {
			c.PrintLog(fmt.Sprintf(msgReminderRemoved, id))
		}
	case "stop_reminder":
		if len(parts) != 2 {
			c.PrintLog(msgFormatStopReminder)
			return
		}

		id := parts[1]

		if err := c.calendar.StopEventReminder(id); err != nil {
			c.PrintLog(err.Error())
		} else {
			c.PrintLog(fmt.Sprintf(msgReminderStopped, id))
		}
	case "list":
		c.ShowEvents()
		c.AddLog(msgShowEvents)
	case "show_log":
		c.ShowLog()
		c.AddLog(msgShowLog)
	case "exit":
		if err := c.calendar.Save(); err != nil {
			c.PrintLog(err.Error())
		} else {
			c.PrintLog(msgCalendarSaved)
		}
		c.PrintLog(msgJournalSave)
		if err := c.Save(); err != nil {
			c.PrintLog(err.Error())
		}
		c.calendar.CloseNotify()
		os.Exit(0)
	case "help":
		ShowCommandList()
		c.AddLog(msgCommandList)
	default:
		c.PrintLog(msgUnknownCommand)
		c.PrintLog(msgUseHelp)
	}
}

func (c *Cmd) completer(d prompt.Document) []prompt.Suggest {
	suggestions := []prompt.Suggest{
		{Text: "add", Description: "Добавить событие"},
		{Text: "update", Description: "Редактировать событие"},
		{Text: "remove", Description: "Удалить событие"},
		{Text: "set_reminder", Description: "Добавить напоминание"},
		{Text: "remove_reminder", Description: "Удалить Напоминание"},
		{Text: "stop_reminder", Description: "Остановить напоминание"},
		{Text: "list", Description: "Показать все события"},
		{Text: "show_log", Description: "Показать логи"},
		{Text: "help", Description: "Показать справку"},
		{Text: "exit", Description: "Выйти из программы"},
	}

	return prompt.FilterHasPrefix(suggestions, d.GetWordBeforeCursor(), true)
}

func (c *Cmd) Run() {
	go func() {
		for msg := range c.calendar.Notification {
			c.PrintLog(msg)

		}
	}()
	p := prompt.New(c.executor, c.completer, prompt.OptionPrefix("> "))
	p.Run()
}

func (c *Cmd) ShowEvents() {
	eventsList := c.calendar.GetEvents()

	if len(eventsList) == 0 {
		c.PrintLog(EmptyList)
		return
	}

	for _, event := range eventsList {
		if event.Reminder == nil {
			fmt.Printf("ID -> %s | %q | %s | %s \n", event.ID, event.Title, event.StartAt.Format("2006-01-02 15:04"), event.Priority)
		} else {
			fmt.Printf("ID -> %s | %q | %s | %s | Reminder -> %q | %s \n", event.ID, event.Title, event.StartAt.Format("2006-01-02 15:04"), event.Priority, event.Reminder.Message, event.Reminder.At.Format("2006-01-02 15:04"))
		}
	}
}
