package cmd

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/Oliwatcher56/calendar-v-0.1.0/storage"
)

type CommandLog struct {
	journal []LogEntry
	mu      sync.Mutex
	storage storage.Store
}

type LogEntry struct {
	Message string
	Time    time.Time
}

func NewLog(s storage.Store) *CommandLog {
	return &CommandLog{
		journal: make([]LogEntry, 0),
		storage: s,
	}
}

func (l *CommandLog) ShowLog() {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, log := range l.journal {
		fmt.Printf("Action -> %s : %s\n", log.Message, log.Time.Format("2006-01-02 15:04"))
	}
}

func (l *CommandLog) AddLog(msg string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	currentLog := LogEntry{
		Message: msg,
		Time:    time.Now(),
	}

	l.journal = append(l.journal, currentLog)
}

func (l *CommandLog) PrintLog(msg string) {
	fmt.Println(msg)
	l.AddLog(msg)
}

func (l *CommandLog) Save() error {

	l.mu.Lock()
	data, err := json.MarshalIndent(l.journal, "", " ")
	l.mu.Unlock()

	if err != nil {
		return err
	}

	return l.storage.Save(data)
}

func (l *CommandLog) Load() error {

	data, err := l.storage.Load()

	if err != nil {
		return err
	}

	localJournal := make([]LogEntry, 0)
	err = json.Unmarshal(data, &localJournal)

	if err != nil {
		return err
	}

	l.mu.Lock()
	l.journal = localJournal
	l.mu.Unlock()

	return nil
}
