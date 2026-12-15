package day7

import (
	"testing"
)

func TestDay7Part1(t *testing.T) {
	input := `
		A is at 10606,13707
		B is +17,-161 from A
		C is -91,+60 from D
		E is at 10379,13888
		G is +0,-0 from H
		SHOVEL is between F and C
		F is at 9960,13817
		D is between E and B
	`
	solution := search(input, "SHOVEL")
	expected := "10185,13797"
	if solution != expected {
		t.Errorf("Expected %v, got %v", expected, solution)
	}
}
