package day4

import "testing"

func TestDay4Base(t *testing.T) {
	input := `
		rgbrgbrgbr
		?rv
		o??v???y
		??bg?v??
		??b?????
		???
	`
	result, _ := Solve(input)
	expected := 16
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}

func TestDay4P2(t *testing.T) {
	for input, want := range map[string]int{"ab\na": 2, " ab \r\n\ta \r\n": 2, "??\n???": 1, "?a\nb?": 2, "": 0} {
		if _, got := Solve(input); got != want {
			t.Errorf("part two for %q = %d, want %d", input, got, want)
		}
	}
}
