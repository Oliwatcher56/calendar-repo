package cmd

const (
	msgUnknownCommand = "Неизвестная команда"
	msgUseHelp        = "Введите 'help' для списка команд"

	msgFormatAdd            = `Формат: add "Название события" "дата и время" "приоритет"`
	msgFormatUpdate         = `Формат: update "id" "заголовок" "дата и время" "приоритет"`
	msgFormatRemove         = `Формат: remove "id"`
	msgFormatSetReminder    = `Формат: set_reminder "id" "напоминание" "дата и время"`
	msgFormatRemoveReminder = `Формат: remove_reminder "id"`
	msgFormatStopReminder   = `Формат: stop_reminder "id"`

	msgEventAdded      = "Событие %q добавлено"
	msgEventUpdated    = "Событие c id %q успешно изменено"
	msgEventRemoved    = "Событие с id %q удалено"
	msgReminderAdded   = "Напоминание %q было добавлено событию с id %q"
	msgReminderRemoved = "Напоминание для события с id %q было удалено"
	msgReminderStopped = "Напоминание для события с id %q было остановлено"
	msgCalendarSaved   = "Календарь успешно сохранён"
	msgJournalSave     = "Сохраняем журнал"

	msgShowLog     = "Вывод журнала"
	msgShowEvents  = "Вывод списка событий"
	msgCommandList = "Вывод списка команд"
)
