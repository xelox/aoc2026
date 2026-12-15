package day1

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func Solve(input string) (int, int, error) {
	counts := map[int]int{}
	for i, line := range strings.Split(input, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		id, err := strconv.Atoi(line)
		if err != nil {
			return 0, 0, fmt.Errorf("line %d: invalid ID: %w", i+1, err)
		}
		counts[id]++
	}
	if len(counts) < 3 {
		return 0, 0, errors.New("need at least three distinct IDs")
	}
	ids := make([]int, 0, len(counts))
	for id := range counts {
		ids = append(ids, id)
	}
	// Rank by descending frequency, then ascending ID.
	slices.SortFunc(ids, func(a, b int) int {
		return cmp.Or(cmp.Compare(counts[b], counts[a]), cmp.Compare(a, b))
	})
	n := len(ids)
	return ids[0] * ids[1] * ids[2], ids[n-1] * ids[n-2] * ids[n-3], nil
}
