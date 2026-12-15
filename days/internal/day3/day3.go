package day3

import (
	"strings"
)

func Solve(input string) (int, int) {
	return part1(input), part2(input)
}

func part1(input string) int {
	matrix := [][]rune{}
	for line := range strings.SplitSeq(strings.TrimSpace(input), "\n") {
		matrix = append(matrix, []rune(strings.TrimSpace(line)))
	}

	mapHeight := len(matrix)
	mapWidth := len(matrix[0])

	countedSquares := 0
	for y := range mapHeight {
		for x := range mapWidth {
			topLeft := matrix[y][x]
			if topLeft != '#' {
				continue
			}

			maxSide := min(mapHeight-y, mapWidth-x)
			for i := 1; i < maxSide; i++ {
				if matrix[y][x+i] != '#' {
					continue
				}
				if matrix[y+i][x+i] != '#' {
					continue
				}
				if matrix[y+i][x] != '#' {
					continue
				}
				countedSquares += 1
			}
		}
	}

	return countedSquares
}

type vector struct {
	x int
	y int
}

func vectorSub(a vector, b vector) vector {
	return vector{
		x: a.x - b.x,
		y: a.y - b.y,
	}
}

func vectorAdd(a vector, b vector) vector {
	return vector{
		x: a.x + b.x,
		y: a.y + b.y,
	}
}

func perpendicularVectors(v vector) (vector, vector) {
	return vector{x: -v.y, y: v.x}, vector{x: v.y, y: -v.x}
}

func clipTest(v vector, minX, minY, maxX, maxY int) bool {
	return v.x >= minX && v.x <= maxX && v.y >= minY && v.y <= maxY
}

func part2(input string) int {
	matrix := [][]rune{}
	treeCoordinates := []vector{}
	for y, line := range strings.Split(strings.TrimSpace(input), "\n") {
		v := []rune(strings.TrimSpace(line))
		for x, char := range v {
			if char == '#' {
				treeCoordinates = append(treeCoordinates, vector{x, y})
			}
		}
		matrix = append(matrix, v)
	}

	mapHeight := len(matrix)
	mapWidth := len(matrix[0])

	countedSquares := 0
	for i, a := range treeCoordinates {
		for j := i + 1; j < len(treeCoordinates); j++ {
			b := treeCoordinates[j]
			testAndMark := func(c, d vector) {
				if clipTest(c, 0, 0, mapWidth-1, mapHeight-1) && clipTest(d, 0, 0, mapWidth-1, mapHeight-1) {
					a1Char := matrix[c.y][c.x]
					b1Char := matrix[d.y][d.x]
					if a1Char == '#' && b1Char == '#' {
						countedSquares += 1
					}
				}
			}
			p1, p2 := perpendicularVectors(vectorSub(a, b))
			testAndMark(vectorAdd(a, p1), vectorAdd(b, p1))
			testAndMark(vectorAdd(a, p2), vectorAdd(b, p2))
		}
	}
	return countedSquares / 4
}
