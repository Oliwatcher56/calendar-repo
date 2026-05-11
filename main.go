package main

import (
	"fmt"

	"github.com/Oliwatcher56/calendar-app/calendar"
	"github.com/Oliwatcher56/calendar-app/events"
)

func main() {

	e, err := events.NewEvent("Module 3 done", "2026-05-12 00:55")
	if err != nil {
		fmt.Println("Ошибка создания события", err)
		return
	}
	calendar.AddEvent("First events", e)
	calendar.ShowEvent()
}
