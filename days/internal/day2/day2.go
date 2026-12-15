package day2

import (
	"strings"
)

func Solve(input string) (int, int) {
	return part1(input), part2(input)
}

func part1(input string) int {
	pattern := "roygbv"
	patternPos := strings.IndexRune(pattern, rune(input[0]))
	dist := patternPos
	for _, c := range []rune(input)[1:] {
		nextWaypointPatternPos := strings.IndexRune(pattern, c)
		if nextWaypointPatternPos == -1 {
			continue
		}
		if nextWaypointPatternPos <= patternPos {
			distDt := len(pattern) - patternPos + nextWaypointPatternPos
			dist += distDt
		} else {
			distDt := nextWaypointPatternPos - patternPos
			dist += distDt
		}
		patternPos = nextWaypointPatternPos
	}
	return dist
}

func part2(input string) int {
	waypointsMap := map[rune]int{}
	for _, c := range input {
		_, exists := waypointsMap[c]
		if exists {
			waypointsMap[c] += 1
		} else {
			waypointsMap[c] = 0
		}
	}
	dist := 0
	slowestPath := "rvbgyo"
	pattern := "roygbv"
	lastWaypoint := 'r'
	for _, waypoint := range slowestPath {
		occurance, exists := waypointsMap[waypoint]
		if exists {
			dist += 6 * occurance
			if lastWaypoint == 'r' && waypoint == 'r' {
				dist += 6
			} else {
				dt := 0
				nextWaypointPatternPos := strings.IndexRune(pattern, waypoint)
				currentPatternPos := strings.IndexRune(pattern, lastWaypoint)
				if nextWaypointPatternPos <= currentPatternPos {
					dt = len(pattern) - currentPatternPos + nextWaypointPatternPos
					dist += dt
				} else {
					dt = nextWaypointPatternPos - currentPatternPos
					dist += dt
				}
			}
			lastWaypoint = waypoint
		}
	}
	return dist
}
