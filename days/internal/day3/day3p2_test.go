package day3

import (
	"testing"
)

func TestD3P2DefaultOne(t *testing.T) {
	input := `
	.#...
	....#
	.....
	#....
	...#.
	`
	result := part2(input)
	expected := 1
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}

func TestD3P2DefaultTwo(t *testing.T) {
	input := `
	..#....
	....#..
	.#....#
	...#...
	#....#.
	..#....
	....#..
	`
	result := part2(input)
	expected := 6
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}

func TestD3P2DefaultThree(t *testing.T) {
	input := `
	#######
	#######
	#######
	#######
	#######
	#######
	#######
	`
	result := part2(input)
	expected := 196
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}
