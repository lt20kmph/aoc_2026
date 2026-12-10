package days

import (
	"aoc_2026/internal/aoc"
	"math"
	"strings"
)

// Day 8: https://adventofcode.com/2026/day/8

func init() {
	Register(8, day08Part1, day08Part2)
}

func extend(s string, n int) string {
	runes := []rune(s)
	for i := range n + 1 {
		runes = append(runes, runes[2*n-i])
	}
	return string(runes)
}

type Input8 struct {
	seed   string
	start  int
	length int
}

func parseInput8(input string) Input8 {
	lines := aoc.Lines(input)

	seed := strings.TrimPrefix(lines[0], "Seed: ")
	start := aoc.MustAtoi(strings.TrimPrefix(lines[1], "Password start: "))
	length := aoc.MustAtoi(strings.TrimPrefix(lines[2], "Password length: "))
	return Input8{seed: seed, start: start, length: length}
}

func day08Part1(input string) any {
	input8 := parseInput8(input)
	s := input8.seed
	n := 0

	for len(s) < input8.length+input8.start {
		s = extend(s, n)
		n++
	}

	runes := []rune(s)

	return string(runes[input8.start-1 : input8.start+input8.length-1])
}

func L8(input Input8, n int) int {
	return len(input.seed) + n*(n+1)/2
}

func findValueAt(input Input8, a int) string {

	if a < len(input.seed) {
		return string([]rune(input.seed)[a])
	}

	n := int(math.Sqrt(float64(a - len(input.seed))))

	for a-L8(input, n) > 0 {
		n++
	}

	i := a - L8(input, n)

	if i < 0 {
		n = n - 1
		i = a - L8(input, n)
	}

	return findValueAt(input, 2*n-i)

}

func day08Part2(input string) any {

	input8 := parseInput8(input)
	N := 100000000000000

	var result []string

	for i := range input8.length {
		v := findValueAt(input8, input8.start+i-1+N)
		result = append(result, v)
	}

	return strings.Join(result, "")
}

// L(n) = L_seed + n(n+1)/2
// for i < n
// s[2n-i] = s[L(n)+i]
// N = L_seed + n^2/2 + n/2 + i
// min(n: L(n) > start + length)
