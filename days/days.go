// Package days exposes one solver per puzzle.
package days

import (
	"github.com/xelox/aoc2026/days/internal/day1"
	"github.com/xelox/aoc2026/days/internal/day2"
	"github.com/xelox/aoc2026/days/internal/day3"
	"github.com/xelox/aoc2026/days/internal/day4"
	"github.com/xelox/aoc2026/days/internal/day5"
	"github.com/xelox/aoc2026/days/internal/day6"
	"github.com/xelox/aoc2026/days/internal/day7"
)

func SolveDay1(input string) (int, int, error) {
	return day1.Solve(input)
}

func SolveDay2(input string) (int, int) {
	return day2.Solve(input)
}

func SolveDay3(input string) (int, int) {
	return day3.Solve(input)
}

func SolveDay4(input string) (int, int) {
	return day4.Solve(input)
}

func SolveDay5(input string) (int, int) {
	return day5.Solve(input)
}

func SolveDay6(input string) (int, string) {
	return day6.Solve(input)
}

func SolveDay7(input string) (string, string) {
	return day7.Solve(input)
}
