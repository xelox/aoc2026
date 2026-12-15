package day2

import (
	"testing"
)

func TestP2Default1(t *testing.T) {
	program := "vrvbvg"
	expected := 33
	result := part2(program)
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}

func TestP2Default2(t *testing.T) {
	program := "groovyyoyo"
	expected := 55
	result := part2(program)
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}

func TestP2Default3(t *testing.T) {
	program := "roygbvroygbvroygbv"
	expected := 103
	result := part2(program)
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}
