package calendar

import (
	"fmt"

	"github.com/Oliwatcher56/calendar-app/events"
)

var eventsMap = make(map[string]events.Event)

func AddEvent(key string, e events.Event) {
	eventsMap[key] = e
	fmt.Println("Событие добавлено:", e.Title)
}

func ShowEvent() {
	for k, v := range eventsMap {
		fmt.Printf("%s -> %s | %s", k, v.Title, v.StartAt)
	}
}
