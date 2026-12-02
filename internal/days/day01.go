package days

import (
	"aoc_2026/internal/aoc"
	"cmp"
	"maps"
	"slices"
)

// Day 1: https://adventofcode.com/2026/day/1

func init() {
	Register(1, day01Part1, day01Part2)
}

func day01(input string, day int) any {
	// Parse the input (aoc.Lines, aoc.MustAtoi, ...) and return the answer.
	lines := aoc.Map(aoc.Lines(input), aoc.MustAtoi)
	counts := make(map[int]int)
	for _, v := range lines {
		counts[v] += 1
	}

	sorted := slices.SortedFunc(maps.Keys(counts), func(a, b int) int {
		if day == 1 {
			return cmp.Compare(counts[b], counts[a])
		} else {
			return cmp.Compare(counts[a], counts[b])
		}
	})

	return sorted[0] * sorted[1] * sorted[2]
}

func day01Part1(input string) any {
	return day01(input, 1)
}

func day01Part2(input string) any {
	return day01(input, 2)
}
