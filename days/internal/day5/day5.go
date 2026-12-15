package day5

import (
	"fmt"
	"strconv"
	"strings"
)

func Solve(input string) (int, int) {
	tokens := tokenize(strings.TrimSpace(input))
	return part1(tokens), part2(tokens)
}

func part1(tokens []token) int {
	seen := map[int]bool{}
	sum := 0
	var visit func(int, int)
	visit = func(display, depth int) {
		if !seen[display] {
			seen[display] = true
			sum += display
		}
		if depth == 3 {
			return
		}
		for _, tok := range tokens {
			visit(apply(display, tok), depth+1)
		}
	}
	// Only appending or replacing zero can change the initial display.
	for _, tok := range tokens {
		switch t := tok.(type) {
		case appender:
			visit(t.v, 1)
		case replace:
			if t.from == 0 {
				visit(t.to, 1)
			}
		}
	}
	return sum
}

func part2(tokens []token) int {
	visited := make([]bool, 10_000)
	visited[0] = true
	var recursiveSearch func(display int)
	recursiveSearch = func(display int) {
		for _, t := range tokens {
			next := apply(display, t)
			if next > 9999 || visited[next] {
				continue
			}
			visited[next] = true
			recursiveSearch(next)
		}
	}
	recursiveSearch(0)
	output := 0
	for i, visited := range visited {
		if visited {
			output += i
		}
	}
	return output
}

func apply(display int, instruction token) int {
	var output int
	switch i := instruction.(type) {
	case appender:
		output = display*10 + i.v
	case scalar:
		output = display * i.v
	case replace:
		output = i.recomposeDecimal(decomposeDecimal(display))
	case division:
		output = display / i.v
	case backspace:
		output = display / 10
	case octal:
		output = toOctal(display)
	}
	return output
}

func printTokens(tokens []token) string {
	output := new(strings.Builder)
	for _, tok := range tokens {
		switch t := tok.(type) {
		case appender:
			fmt.Fprintf(output, "[%d]", t.v)
		case scalar:
			fmt.Fprintf(output, "[*%d]", t.v)
		case backspace:
			output.WriteString("[bksp]")
		case octal:
			output.WriteString("[oct]")
		case division:
			fmt.Fprintf(output, "[/%d]", t.v)
		case replace:
			fmt.Fprintf(output, "[%d->%d]", t.from, t.to)
		}
	}
	return output.String()
}

func toOctal(n int) int {
	result := 0
	place := 1

	for n > 0 {
		result += (n % 8) * place
		n /= 8
		place *= 10
	}

	return result
}

func decomposeDecimal(n int) [][2]int {
	result := [][2]int{}

	exponent := 0
	for n > 0 {
		digit := n % 10
		result = append(result, [2]int{digit, exponent})
		n /= 10
		exponent++
	}

	return result
}

func (r replace) recomposeDecimal(input [][2]int) int {
	if len(input) == 0 {
		if r.from == 0 {
			return r.to
		} else {
			return 0
		}
	}
	output := 0
	for _, d := range input {
		power := 1
		for range d[1] {
			power *= 10
		}
		if d[0] == r.from {
			output += r.to * power
		} else {
			output += d[0] * power
		}
	}
	return output
}

func tokenize(input string) []token {
	context := new(strings.Builder)
	tokens := []token{}
	for _, c := range input {
		if c == '[' {
			context.Reset()
			continue
		}
		if c == ']' {
			tokens = append(tokens, getToken(context.String()))
			continue
		}
		context.WriteRune(c)
	}
	return tokens
}

func getToken(input string) token {
	if input == "bksp" {
		return backspace{}
	}
	if input == "oct" {
		return octal{}
	}
	if input[0] == '*' {
		v, err := strconv.Atoi(input[1:])
		if err != nil {
			errMsg := fmt.Sprintf("Failed to parse an expected integer string. Input: \"%s\"", input)
			panic(errMsg)
		}
		return scalar{v: v}
	}
	if input[0] == '/' {
		v, err := strconv.Atoi(input[1:])
		if err != nil {
			errMsg := fmt.Sprintf("Failed to parse an expected integer string. Input: \"%s\"", input)
			panic(errMsg)
		}
		return division{v: v}
	}

	if len(input) == 4 {
		if input[1:3] == "->" {
			from, err := strconv.Atoi(input[0:1])
			if err != nil {
				errMsg := fmt.Sprintf("Failed to parse an expected integer string. Input: \"%s\"", input)
				panic(errMsg)
			}
			to, err := strconv.Atoi(input[3:4])
			if err != nil {
				errMsg := fmt.Sprintf("Failed to parse an expected integer string. Input: \"%s\"", input)
				panic(errMsg)
			}
			return replace{from: from, to: to}
		}

	}
	v, err := strconv.Atoi(input)
	if err != nil {
		errMsg := fmt.Sprintf("Failed to parse an expected integer string. Input: \"%s\"", input)
		panic(errMsg)
	}
	return appender{v: v}
}

type backspace struct{}
type octal struct{}
type replace struct {
	from int
	to   int
}
type division struct {
	v int
}
type scalar struct {
	v int
}
type appender struct {
	v int
}

type token interface {
	isToken()
}

func (backspace) isToken() {}
func (octal) isToken()     {}
func (replace) isToken()   {}
func (division) isToken()  {}
func (scalar) isToken()    {}
func (appender) isToken()  {}
