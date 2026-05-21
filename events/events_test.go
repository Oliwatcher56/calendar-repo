package events

import "testing"

func TestNewEvent(t *testing.T) {
	title, date, priority := "Take a shower", "2026-05-20 23:40", "medium"
	_, err := NewEvent(title, date, Priority(priority))
	if err != nil {
		t.Errorf("Expected no error for new event, got %v", err)
	}

	title, date, priority = "Watch new season of boys", "2026-05-25 21:20", "high"
	_, err = NewEvent(title, date, Priority(priority))
	if err != nil {
		t.Errorf("Expected no error for new event, got %v", err)
	}

	title, date, priority = "Watch new season of boys", "not-a-date", "high"
	_, err = NewEvent(title, date, Priority(priority))
	if err == nil {
		t.Errorf("Expected an error for new event, got %v", err)
	}

	title, date, priority = "Watch new season of boys", "2026-05-25 21:20", "very low"
	_, err = NewEvent(title, date, Priority(priority))
	if err == nil {
		t.Errorf("Expected an error for new event, got %v", err)
	}

	title, date, priority = " -", "2026-05-25 21:20", "high"
	_, err = NewEvent(title, date, Priority(priority))
	if err == nil {
		t.Errorf("Expected an error for new event, got %v", err)
	}

}

func TestPriorityValidate(t *testing.T) {
	err := Priority("low").Validate()
	if err != nil {
		t.Errorf("Expected no error for current priority, got %v", err)
	}

	err = Priority("medium").Validate()
	if err != nil {
		t.Errorf("Expected no error for current priority, got %v", err)
	}

	err = Priority("high").Validate()
	if err != nil {
		t.Errorf("Expected no error for current priority, got %v", err)
	}

	err = Priority("mid").Validate()
	if err == nil {
		t.Errorf("Expected an error for current priority, got %v", err)
	}

	err = Priority("big").Validate()
	if err == nil {
		t.Errorf("Expected an error for current priority, got %v", err)
	}

	err = Priority("HiGh").Validate()
	if err == nil {
		t.Errorf("Expected an error for current priority, got %v", err)
	}
}

func BenchmarkNewEvent(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, _ = NewEvent("Take a shower", "2026-05-20 23:40", "medium")
	}
}
