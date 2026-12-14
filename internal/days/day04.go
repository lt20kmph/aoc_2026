package days

import (
	"aoc_2026/internal/aoc"
	"slices"
	"strings"
)

// Day 4: https://adventofcode.com/2026/day/4

func init() {
	Register(4, day04Part1, day04Part2)
}

func generatedByPeriod(runes []rune, p int) bool {
	for i := range p {
		var r rune
		properR := false
		for j := i; j < len(runes); j += p {
			c := runes[j]
			if c == '?' {
				continue
			}
			if !properR {
				r, properR = c, true
			} else if c != r {
				return false
			}

		}
	}
	return true
}

func minPeriod(line string) int {
	runes := []rune(line)
	n := len(runes)
	for p := 1; p < n; p++ {
		if generatedByPeriod(runes, p) {
			return p
		}
	}
	return n
}

func day04Part1(input string) any {
	lines := aoc.Lines(input)
	var counts []int

	for _, line := range lines {
		counts = append(counts, minPeriod(line))
	}
	return aoc.Fold(slices.Values(counts), 0, func(x, y int) int { return x + y })
}

func day04Part2(input string) any {
	lines := aoc.Lines(input)
	barcode := strings.Join(lines, "")
	return minPeriod(barcode)
}
