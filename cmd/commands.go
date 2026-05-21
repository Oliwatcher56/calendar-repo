package cmd

import "fmt"

type Command struct {
	Text        string
	Description string
	Signature   string
}

var CommandsList = []Command{
	{Text: "add", Description: "Добавить событие", Signature: "add \"title\" \"yyyy-mm-dd 12:38\" \"priority\""},
	{Text: "update", Description: "Редактировать событие", Signature: "update \"id\" \"new title or title\" \"yyyy-mm-dd 12:38\" \"new priority or priority\""},
	{Text: "remove", Description: "Удалить событие", Signature: "remove \"id\" "},
	{Text: "set_reminder", Description: "Добавить напоминание", Signature: "set_reminder \"id\" \"message\" \"yyyy-mm-dd 12:38\""},
	{Text: "remove_reminder", Description: "Удалить напоминание", Signature: "remove_reminder \"id\" "},
	{Text: "stop_reminder", Description: "Остановить напоминание", Signature: "stop_reminder \"id\" "},
	{Text: "list", Description: "Показать все события", Signature: "list"},
	{Text: "show_log", Description: "Показать логи", Signature: "show_log"},
	{Text: "help", Description: "Показать справку", Signature: "help"},
	{Text: "exit", Description: "Выйти из программы", Signature: "exit"},
}

func (c Command) PrintCommand() {
	fmt.Printf("Команда -> %s | Описание -> %s | Сигнатура -> %s \n", c.Text, c.Description, c.Signature)
}

func ShowCommandList() {
	for _, command := range CommandsList {
		command.PrintCommand()
	}
}
