package validation

import "testing"

func TestIsValidTitle(t *testing.T) {
	title := "Go for a walk"
	result := IsValidTitle(title)
	if !result {
		t.Errorf("Expected \"true\" for title, got %v", result)
	}

	title = "Check messages 1 to 20"
	result = IsValidTitle(title)
	if !result {
		t.Errorf("Expected \"true\" for title, got %v", result)
	}

	title = "a "
	result = IsValidTitle(title)
	if result {
		t.Errorf("Expected \"false\" for title, got %v", result)
	}

	title = " "
	result = IsValidTitle(title)
	if result {
		t.Errorf("Expected \"false\" for title, got %v", result)
	}
}
