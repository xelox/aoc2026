package day1

import (
	"strings"
	"testing"
)

func TestSolve(t *testing.T) {
	for _, tc := range []struct {
		input       string
		top, bottom int
	}{
		{" 2\r\n2\n2\n2\n\n3\n3\n3\n5\n5\n7", 30, 105},
		{"7\n5\n2\n3", 30, 105},
	} {
		a, b, err := Solve(tc.input)
		if err != nil || a != tc.top || b != tc.bottom {
			t.Errorf("Solve(%q) = (%d, %d, %v), want (%d, %d, nil)", tc.input, a, b, err, tc.top, tc.bottom)
		}
	}
}

func TestInvalidInput(t *testing.T) {
	if _, _, err := Solve("1\n2\n3\nx"); err == nil || !strings.Contains(err.Error(), "line 4") {
		t.Errorf("expected error on line 4, got %v", err)
	}
	if _, _, err := Solve("1\n1\n2"); err == nil {
		t.Error("expected error for two distinct IDs")
	}
}
