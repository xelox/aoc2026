package day2

import (
	"testing"
)

func TestFullWrap(t *testing.T) {
	program := "ggg"
	result := part1(program)
	expected := 2*6 + 3
	if result != 2*6+3 {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}

func TestHalfWrap(t *testing.T) {
	program := "grb"
	result := part1(program)
	expected := 6 + 4
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}

func TestContinous(t *testing.T) {
	program := "rgv"
	result := part1(program)
	expected := 5
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}

func TestDefaultTest(t *testing.T) {
	program := "obbvb"
	result := part1(program)
	expected := 16
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}

func TestDefaultTest2(t *testing.T) {
	program := "roygbv"
	result := part1(program)
	expected := 5
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}

func TestDefaultTest3(t *testing.T) {
	program := "vbgyor"
	result := part1(program)
	expected := 30
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}

func TestDefaultTest4(t *testing.T) {
	program := "vvvvvv"
	result := part1(program)
	expected := 35
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}
