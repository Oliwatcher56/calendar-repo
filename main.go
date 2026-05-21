package main

import (
	"fmt"
	"os"

	"github.com/Oliwatcher56/calendar-v-0.1.0/calendar"
	"github.com/Oliwatcher56/calendar-v-0.1.0/cmd"
	"github.com/Oliwatcher56/calendar-v-0.1.0/storage"
)

func main() {

	//js := storage.NewJsonStorage("calendar.json")
	calendarStorage := storage.NewZipStorage("calendar.zip")
	newCalendar := calendar.NewCalendar(calendarStorage)

	logStorage := storage.NewJsonStorage("log.json")
	newLog := cmd.NewLog(logStorage)

	calendarErr := newCalendar.Load()
	if calendarErr != nil {
		if os.IsNotExist(calendarErr) {
			fmt.Println("Файл не найден, программа запущена с пуcтым календарем")
		} else {
			fmt.Println("Ошибка загрузки:", calendarErr)
			return
		}
	}

	logErr := newLog.Load()
	if logErr != nil {
		if os.IsNotExist(logErr) {
			fmt.Println("Файл не найден, программа запущена с пуcтым журналом")
		} else {
			fmt.Println("Ошибка загрузки:", logErr)
			return
		}
	}

	defer func() {
		if err := newCalendar.Save(); err != nil {
			fmt.Println("Ошибка сохранения:", err)
		}
	}()

	defer func() {
		if err := newLog.Save(); err != nil {
			fmt.Println("Ошибка сохранения:", err)
		}
	}()

	cli := cmd.NewCmd(newCalendar, newLog)
	cli.Run()

}
