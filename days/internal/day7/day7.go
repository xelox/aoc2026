package day7

import (
	"fmt"
	"strconv"
	"strings"
)

func Solve(input string) (string, string) {
	return search(input, "SHOVEL"), search(input, "X")
}

func search(input string, target string) string {
	cache := parseInput(input)
	shovelInstruction := cache[target]
	return strFromVec(shovelInstruction.resolve(cache))
}

func parseInput(input string) map[string]instruction {
	cache := map[string]instruction{}
	for line := range strings.SplitSeq(strings.TrimSpace(input), "\n") {
		str := strings.TrimSpace(line)
		segments := strings.Split(str, " ")
		objectTag := segments[0]
		typeTeller := segments[2]
		if typeTeller == "at" {
			position := vecFromStr(segments[3])
			cache[objectTag] = anchor{position}
		} else if typeTeller == "between" {
			a := segments[3]
			b := segments[5]
			cache[objectTag] = between{a, b}
		} else {
			t := vecFromStr(segments[2])
			from := segments[4]
			cache[objectTag] = translation{t, from}
		}
	}
	return cache
}

type vector struct {
	x int
	y int
}

func strFromVec(input vector) string {
	return fmt.Sprintf("%d,%d", input.x, input.y)
}

func vecFromStr(input string) vector {
	parts := strings.Split(input, ",")
	if len(parts) != 2 {
		panic("string not in the form of \"x,y\"")
	}
	x, err := strconv.Atoi(parts[0])
	if err != nil {
		panic("failed to parse string to integer")
	}
	y, err := strconv.Atoi(parts[1])
	if err != nil {
		panic("failed to parse string to integer")
	}
	return vector{x, y}
}

func midPoint(a vector, b vector) vector {
	return vector{x: (a.x + b.x) / 2, y: (a.y + b.y) / 2}
}

func add(a, b vector) vector {
	return vector{x: a.x + b.x, y: a.y + b.y}
}

type between struct {
	a string
	b string
}

type translation struct {
	t    vector
	from string
}

type anchor struct {
	position vector
}

type instruction interface {
	resolve(map[string]instruction) vector
}

func (x between) resolve(cache map[string]instruction) vector {
	instructionA := cache[x.a]
	instructionB := cache[x.b]
	return midPoint(instructionA.resolve(cache), instructionB.resolve(cache))
}

func (x translation) resolve(cache map[string]instruction) vector {
	instructionFrom := cache[x.from]
	return add(instructionFrom.resolve(cache), x.t)
}

func (x anchor) resolve(cache map[string]instruction) vector {
	return x.position
}
