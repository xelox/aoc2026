package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/xelox/aoc2026/days"
)

func readInput(filename string) string {
	data, err := os.ReadFile("inputs/" + filename)
	if err != nil {
		panic(err)
	}
	return string(data)
}

func main() {
	const lastDay = 7
	day := flag.Int("day", 0, "puzzle day to run (0 runs all days)")
	flag.Parse()
	if *day < 0 || *day > lastDay || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	for d := 1; d <= lastDay; d++ {
		if *day != 0 && *day != d {
			continue
		}
		if *day == 0 && d > 1 {
			fmt.Println()
		}
		first, second, err := solve(d)
		if err != nil {
			fmt.Fprintf(os.Stderr, "day %d: %v\n", d, err)
			os.Exit(1)
		}
		fmt.Printf("d%dp1: %v\nd%dp2: %v\n", d, first, d, second)
	}
}

func solve(day int) (any, any, error) {
	if day == 1 {
		return days.SolveDay1(readInput("day1p1.txt"))
	}
	input := readInput(fmt.Sprintf("day%d.txt", day))
	var first, second any
	switch day {
	case 2:
		first, second = days.SolveDay2(input)
	case 3:
		first, second = days.SolveDay3(input)
	case 4:
		first, second = days.SolveDay4(input)
	case 5:
		first, second = days.SolveDay5(input)
	case 6:
		first, second = days.SolveDay6(input)
	case 7:
		first, second = days.SolveDay7(input)
	default:
		return 0, nil, fmt.Errorf("unknown day %d", day)
	}
	return first, second, nil
}
