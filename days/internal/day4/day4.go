package day4

import "strings"

func Solve(input string) (int, int) {
	var joined strings.Builder
	total := 0
	for line := range strings.SplitSeq(input, "\n") {
		line = strings.TrimSpace(line)
		total += shortestPattern([]rune(line))
		joined.WriteString(line)
	}
	return total, shortestPattern([]rune(joined.String()))
}

func shortestPattern(barcode []rune) int {
	for k := 1; k <= len(barcode); k++ {
		if isValidPattern(barcode, k) {
			return k
		}
	}
	return 0
}

func isValidPattern(input []rune, k int) bool {
	for group := range k {
		baseChar := input[group]
		for offset := group; offset < len(input); offset += k {
			target := input[offset]
			if baseChar == '?' {
				if target != '?' {
					baseChar = target
				}
				continue
			}
			if !(target == baseChar || target == '?') {
				return false
			}
		}
	}
	return true
}
