package day3

import (
	"testing"
)

func TestDefaultOne(t *testing.T) {
	input := `
	#...#
	.....
	.....
	.....
	#...#
	`
	result := part1(input)
	expected := 1
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}

func TestDefaultTwo(t *testing.T) {
	input := `
	.#..#
	.....
	.....
	.#..#
	.....
	`
	result := part1(input)
	expected := 1
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}

func TestDefaultThree(t *testing.T) {
	input := `
	.....
	.....
	.##..
	.##..
	.....
	`
	result := part1(input)
	expected := 1
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}

func TestDefaultFour(t *testing.T) {
	input := `
	#.###
	.##.#
	##.##
	.#.#.
	.##.#
	`
	result := part1(input)
	expected := 1
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}

func TestDefaultFive(t *testing.T) {
	input := `
	#...#..
	.......
	..#...#
	.......
	#...#..
	.......
	..#...#
	`
	result := part1(input)
	expected := 2
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}

func TestDefaultSix(t *testing.T) {
	input := `
	#####
	#####
	#####
	#####
	#####
	`
	result := part1(input)
	expected := 30
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}
