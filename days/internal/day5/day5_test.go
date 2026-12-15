package day5

import (
	"testing"
)

func TestDay5Compute(t *testing.T) {
	input := "[9][9][oct]"
	tokens := tokenize(input)

	expected := 143
	result := 0
	for _, tok := range tokens {
		result = apply(result, tok)
	}

	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}

func TestSolveDay5(t *testing.T) {
	input := "[9] [*9] [/2] [1->9] [oct] [bksp]"

	expected := 4268
	result := part1(tokenize(input))
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}

func TestDay5Octal(t *testing.T) {
	result := toOctal(9)
	expected := 11
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}

func TestDay5Replace(t *testing.T) {
	expected := 99
	r := replace{from: 1, to: 9}
	result := r.recomposeDecimal(decomposeDecimal(11))
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}

func TestDay5P2(t *testing.T) {
	input := "[9] [*9] [/2] [1->9] [oct] [bksp]"
	expected := 35332647
	result := part2(tokenize(input))
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}

func BenchmarkPart1(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		part1(tokenize("[*5] [*6] [1] [oct] [0->8] [bksp] [7] [/3] [1->9]"))
	}
}

func BenchmarkSolve(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		Solve("[9] [*9] [/2] [1->9] [oct] [bksp]")
	}
}
