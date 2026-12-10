package days

import (
	"aoc_2026/internal/aoc"
	"slices"
)

// Day 9: https://adventofcode.com/2026/day/9

func init() {
	Register(9, day09Part1, day09Part2)
}

const L rune = 'L'
const J rune = 'J'
const F rune = 'F'
const SEVEN rune = '7'
const VPIPE rune = '|'
const HPIPE rune = '-'
const TRACE rune = '.'
const BLOCK rune = '#'

var BELOWS = []rune{L, J, VPIPE, TRACE}
var TOPS = []rune{F, SEVEN, VPIPE, TRACE}
var RIGHTS = []rune{J, SEVEN, HPIPE, TRACE}
var LEFTS = []rune{L, F, HPIPE, TRACE}
var PIPES = []rune{L, J, F, SEVEN, VPIPE, HPIPE}

// | takes 2 microseconds to print.
// - takes 3 microseconds to print.
// F takes 5 microseconds to print.
// 7 takes 7 microseconds to print.
// L takes 11 microseconds to print.
// J takes 13 microseconds to print.

var COSTS = map[rune]int{VPIPE: 2, HPIPE: 3, F: 5, SEVEN: 7, L: 11, J: 13}

func day09Part1(input string) any {

	grid := aoc.Map(aoc.Lines(input), func(line string) []rune { return []rune(line) })

	n, m := len(grid), len(grid[0])

	possibilities := [][][]string{}

	fitsF := func(i, j int) bool {
		if j == m-1 || i == n-1 {
			return false
		}
		if i > 0 && slices.Contains([]rune{VPIPE, F, SEVEN}, grid[i-1][j]) {
			return false
		}
		if slices.Contains([]rune{HPIPE, SEVEN, F, BLOCK}, grid[i+1][j]) {
			return false
		}
		if j > 0 && slices.Contains([]rune{HPIPE, F, L}, grid[i][j-1]) {
			return false
		}
		if slices.Contains([]rune{VPIPE, L, F, BLOCK}, grid[i][j+1]) {
			return false
		}
		return true
	}

	fitsL := func(i, j int) bool {
		if j == m-1 || i == 0 {
			return false
		}
		if slices.Contains([]rune{HPIPE, J, L, BLOCK}, grid[i-1][j]) {
			return false
		}
		if i < n-1 && slices.Contains([]rune{VPIPE, L, J}, grid[i+1][j]) {
			return false
		}
		if j > 0 && slices.Contains([]rune{HPIPE, F, L}, grid[i][j-1]) {
			return false
		}
		if slices.Contains([]rune{VPIPE, L, F, BLOCK}, grid[i][j+1]) {
			return false
		}
		return true
	}

	fitsJ := func(i, j int) bool {
		if j == 0 || i == 0 {
			return false
		}
		if slices.Contains([]rune{HPIPE, J, L, BLOCK}, grid[i-1][j]) {
			return false
		}
		if i < n-1 && slices.Contains([]rune{VPIPE, J, L}, grid[i+1][j]) {
			return false
		}
		if slices.Contains([]rune{VPIPE, SEVEN, J, BLOCK}, grid[i][j-1]) {
			return false
		}
		if j < m-1 && slices.Contains([]rune{HPIPE, SEVEN, J}, grid[i][j+1]) {
			return false
		}
		return true
	}

	fitsSEVEN := func(i, j int) bool {
		if j == 0 || i == n-1 {
			return false
		}
		if i > 0 && slices.Contains([]rune{VPIPE, F, SEVEN}, grid[i-1][j]) {
			return false
		}
		if slices.Contains([]rune{HPIPE, SEVEN, F, BLOCK}, grid[i+1][j]) {
			return false
		}
		if slices.Contains([]rune{VPIPE, SEVEN, J, BLOCK}, grid[i][j-1]) {
			return false
		}
		if j < m-1 && slices.Contains([]rune{HPIPE, SEVEN, J}, grid[i][j+1]) {
			return false
		}
		return true
	}

	fitsVPIPE := func(i, j int) bool {
		if i == 0 || i == n-1 {
			return false
		}

		if slices.Contains([]rune{J, L, BLOCK, HPIPE}, grid[i-1][j]) {
			return false
		}
		if slices.Contains([]rune{HPIPE, SEVEN, F, BLOCK}, grid[i+1][j]) {
			return false
		}
		if j > 0 && slices.Contains([]rune{HPIPE, F, L}, grid[i][j-1]) {
			return false
		}
		if j < m-1 && slices.Contains([]rune{HPIPE, SEVEN, J}, grid[i][j+1]) {
			return false
		}
		return true
	}

	fitsHPIPE := func(i, j int) bool {
		if j == 0 || j == m-1 {
			return false
		}

		if i > 0 && slices.Contains([]rune{VPIPE, F, SEVEN}, grid[i-1][j]) {
			return false
		}
		if i < n-1 && slices.Contains([]rune{VPIPE, L, J}, grid[i+1][j]) {
			return false
		}
		if slices.Contains([]rune{VPIPE, SEVEN, J, BLOCK}, grid[i][j-1]) {
			return false
		}
		if slices.Contains([]rune{VPIPE, F, L, BLOCK}, grid[i][j+1]) {
			return false
		}
		return true
	}

	updatePossibilities := func(i, j int) {
		if grid[i][j] != TRACE {
			return
		}

		for _, r := range PIPES {
			switch {
			case r == J && fitsJ(i, j):
				possibilities[i][j] = append(possibilities[i][j], string(J))
			case r == F && fitsF(i, j):
				possibilities[i][j] = append(possibilities[i][j], string(F))
			case r == L && fitsL(i, j):
				possibilities[i][j] = append(possibilities[i][j], string(L))
			case r == SEVEN && fitsSEVEN(i, j):
				possibilities[i][j] = append(possibilities[i][j], string(SEVEN))
			case r == VPIPE && fitsVPIPE(i, j):
				possibilities[i][j] = append(possibilities[i][j], string(VPIPE))
			case r == HPIPE && fitsHPIPE(i, j):
				possibilities[i][j] = append(possibilities[i][j], string(HPIPE))
			}
		}
	}

	cost := 0

	for i := range n {
		possibilities = append(possibilities, [][]string{})
		for j := range m {
			_, ok := COSTS[grid[i][j]]
			if ok {
				cost += COSTS[grid[i][j]] * (1 + i + 1000*j)
			}
			possibilities[i] = append(possibilities[i], []string{})
			updatePossibilities(i, j)
		}
	}

	for true {
		toUpdate := [][2]int{}

		for i := range n {
			for j := range m {
				if len(possibilities[i][j]) == 1 {
					r := []rune(possibilities[i][j][0])[0]
					grid[i][j] = r
					cost += COSTS[r] * (1 + i + 1000*j)
					possibilities[i][j] = []string{}
					toUpdate = append(toUpdate, [2]int{i, j})
				}
			}
		}

		if len(toUpdate) == 0 {
			break
		}

		for _, p := range toUpdate {
			i, j := p[0], p[1]
			if i < n-1 {
				possibilities[i+1][j] = []string{}
				updatePossibilities(i+1, j)
			}
			if i > 0 {
				possibilities[i-1][j] = []string{}
				updatePossibilities(i-1, j)

			}
			if j < m-1 {
				possibilities[i][j+1] = []string{}
				updatePossibilities(i, j+1)
			}
			if j > 0 {
				possibilities[i][j-1] = []string{}
				updatePossibilities(i, j-1)
			}
		}
	}

	return cost
}

func day09Part2(input string) any {
	return nil // replace with the part 2 answer
}
