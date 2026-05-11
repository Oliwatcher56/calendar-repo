package main

import (
	"fmt"
	"time"

	"github.com/Oliwatcher56/calendar-app/calendar"
	"github.com/Oliwatcher56/calendar-app/events"
)

func main() {

	e := events.Event{
		Title:   "Встреча",
		StartAt: time.Now(),
	}

	calendar.AddEvent("First event", e)
	fmt.Println("Календарь обновлён")

}
