package days

import (
	"aoc_2026/internal/aoc"
	"fmt"
	"slices"
	"strings"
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

func costToPrint(grid [][]rune) int {
	n, m := len(grid), len(grid[0])
	cost := 0
	for i := range n {
		for j := range m {
			_, ok := COSTS[grid[i][j]]
			if ok {
				cost += COSTS[grid[i][j]] * (1 + i + 1000*j)
			}

		}
	}
	return cost
}

func gridHasCycle(grid [][]rune, i, j int) ([][]rune, bool, bool) {
	n, m := len(grid), len(grid[0])
	if i == -1 && j == -1 {

	search:
		for I := range n {
			for J := range m {
				if grid[I][J] != BLOCK {
					i = I
					j = J
					break search
				}
			}
		}
	}

	start := [2]int{i, j}
	prev, curr := start, start
	for steps := 0; steps <= n*m; steps++ {
		i, j := curr[0], curr[1]
		if i < 0 || i >= n || j < 0 || j >= m {
			return grid, false, false
		}

		var a, b [2]int
		switch grid[i][j] {
		case J:
			a, b = [2]int{i - 1, j}, [2]int{i, j - 1}
		case F:
			a, b = [2]int{i, j + 1}, [2]int{i + 1, j}
		case L:
			a, b = [2]int{i, j + 1}, [2]int{i - 1, j}
		case SEVEN:
			a, b = [2]int{i, j - 1}, [2]int{i + 1, j}
		case VPIPE:
			a, b = [2]int{i - 1, j}, [2]int{i + 1, j}
		case HPIPE:
			a, b = [2]int{i, j - 1}, [2]int{i, j + 1}
		default:
			return grid, false, false
		}

		var next [2]int
		switch {
		case steps == 0:
			next = b
		case prev == a:
			next = b
		case prev == b:
			next = a
		default:
			return grid, false, false
		}

		if steps > 0 && curr == start {
			traceCells := 0
			for _, row := range grid {
				for _, tile := range row {
					if tile != BLOCK {
						traceCells++
					}
				}
			}
			return grid, steps == traceCells, true
		}
		prev, curr = curr, next
	}
	return grid, false, false
}

func fitsF(grid [][]rune, i, j int) bool {
	n, m := len(grid), len(grid[0])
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

func fitsL(grid [][]rune, i, j int) bool {
	n, m := len(grid), len(grid[0])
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

func fitsJ(grid [][]rune, i, j int) bool {
	n, m := len(grid), len(grid[0])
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

func fitsSEVEN(grid [][]rune, i, j int) bool {
	n, m := len(grid), len(grid[0])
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

func fitsVPIPE(grid [][]rune, i, j int) bool {
	n, m := len(grid), len(grid[0])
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

func fitsHPIPE(grid [][]rune, i, j int) bool {
	n, m := len(grid), len(grid[0])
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

func updatePossibilities(grid [][]rune, possibilities [][][]string, i, j int) {
	if grid[i][j] != TRACE {
		return
	}

	for _, r := range PIPES {
		switch {
		case r == J && fitsJ(grid, i, j):
			possibilities[i][j] = append(possibilities[i][j], string(J))
		case r == F && fitsF(grid, i, j):
			possibilities[i][j] = append(possibilities[i][j], string(F))
		case r == L && fitsL(grid, i, j):
			possibilities[i][j] = append(possibilities[i][j], string(L))
		case r == SEVEN && fitsSEVEN(grid, i, j):
			possibilities[i][j] = append(possibilities[i][j], string(SEVEN))
		case r == VPIPE && fitsVPIPE(grid, i, j):
			possibilities[i][j] = append(possibilities[i][j], string(VPIPE))
		case r == HPIPE && fitsHPIPE(grid, i, j):
			possibilities[i][j] = append(possibilities[i][j], string(HPIPE))
		}
	}
}

func buildPossibilities(grid [][]rune) [][][]string {
	n, m := len(grid), len(grid[0])

	possibilities := [][][]string{}

	for i := range n {
		possibilities = append(possibilities, [][]string{})
		for j := range m {
			possibilities[i] = append(possibilities[i], []string{})
			updatePossibilities(grid, possibilities, i, j)
		}
	}
	return possibilities
}

func updatePossibilitiesNbrs(grid [][]rune, possibilities [][][]string, i, j int) {
	n, m := len(grid), len(grid[0])
	if i < n-1 {
		possibilities[i+1][j] = []string{}
		updatePossibilities(grid, possibilities, i+1, j)
	}
	if i > 0 {
		possibilities[i-1][j] = []string{}
		updatePossibilities(grid, possibilities, i-1, j)

	}
	if j < m-1 {
		possibilities[i][j+1] = []string{}
		updatePossibilities(grid, possibilities, i, j+1)
	}
	if j > 0 {
		possibilities[i][j-1] = []string{}
		updatePossibilities(grid, possibilities, i, j-1)
	}

}

func fillGrid(grid [][]rune, possibilities [][][]string) ([][]rune, [][][]string) {
	grid, possibilities, _ = propagate(grid, possibilities, false)
	return grid, possibilities
}

func propagate(grid [][]rune, possibilities [][][]string, pruneCycles bool) ([][]rune, [][][]string, bool) {
	n, m := len(grid), len(grid[0])

	for true {
		toUpdate := [][2]int{}

		for i := range n {
			for j := range m {
				if len(possibilities[i][j]) == 1 {
					r := []rune(possibilities[i][j][0])[0]
					grid[i][j] = r
					if pruneCycles {
						if _, isFullSize, closed := gridHasCycle(grid, i, j); !isFullSize && closed {
							return grid, possibilities, false
						}
					}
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
			updatePossibilitiesNbrs(grid, possibilities, i, j)
		}
	}
	return grid, possibilities, true
}

func day09Part1(input string) any {

	grid := aoc.Map(aoc.Lines(input), func(line string) []rune { return []rune(line) })
	possibilities := buildPossibilities(grid)
	grid, _ = fillGrid(grid, possibilities)

	return costToPrint(grid)
}

func printGrid(grid [][]rune) {
	for _, row := range grid {
		fmt.Println(
			strings.Join(
				aoc.Map(row, func(r rune) string { return string(r) }),
				"",
			),
		)
	}
	grid, possibilities := fillGrid(grid, buildPossibilities(grid))
	fmt.Println("Grid is complete: ", isComplete(grid))
	fmt.Println("Grid is valid: ", isValid(grid, possibilities))
}

func isValid(grid [][]rune, possibilities [][][]string) bool {
	n, m := len(grid), len(grid[0])
	for i := range n {
		for j := range m {
			if grid[i][j] == TRACE && len(possibilities[i][j]) == 0 {
				return false
			}
		}
	}
	return true
}

type Candidate struct {
	x, y int
	r    rune
}

func candidates(grid [][]rune, possibilities [][][]string) []Candidate {
	n, m := len(grid), len(grid[0])

	cs := []Candidate{}

	u := 2

	for len(cs) == 0 && u <= 6 {
	search:
		for i := range n {
			for j := range m {
				if len(possibilities[i][j]) == u && grid[i][j] == TRACE {
					for _, r := range possibilities[i][j] {
						cs = append(cs, Candidate{x: i, y: j, r: []rune(r)[0]})
					}
					break search
				}
			}
		}
		u++
	}

	return cs

}

func isComplete(grid [][]rune) bool {
	n, m := len(grid), len(grid[0])
	for i := range n {
		for j := range m {
			if grid[i][j] == TRACE {
				return false
			}
		}
	}
	return true
}

func copyGrid(grid [][]rune) [][]rune {
	result := [][]rune{}
	for _, row := range grid {
		result = append(result, slices.Clone(row))
	}
	return result
}

func copyPossibilities(possibilities [][][]string) [][][]string {
	result := [][][]string{}
	for _, row := range possibilities {
		newRow := [][]string{}
		for _, ps := range row {
			newRow = append(newRow, slices.Clone(ps))
		}
		result = append(result, newRow)
	}
	return result
}

func backtrack(grid [][]rune, possibilities [][][]string, i, j int) ([][]rune, bool) {

	grid, possibilities, ok := propagate(grid, possibilities, true)
	if !ok {
		return grid, false
	}

	if grid, isFullSize, closed := gridHasCycle(grid, i, j); !isFullSize && closed {
		return grid, false
	}

	if !isValid(grid, possibilities) {
		return grid, false
	}

	if isComplete(grid) {
		if grid, isFullSize, closed := gridHasCycle(grid, -1, -1); isFullSize && closed {
			return grid, true
		}
	}

	cs := candidates(grid, possibilities)

	for _, cand := range cs {

		cgrid := copyGrid(grid)
		cgrid[cand.x][cand.y] = cand.r

		cpossibilities := copyPossibilities(possibilities)
		cpossibilities[cand.x][cand.y] = nil
		updatePossibilitiesNbrs(cgrid, cpossibilities, cand.x, cand.y)

		if grid, ok := backtrack(cgrid, cpossibilities, cand.x, cand.y); ok {
			return grid, true
		}

	}
	return grid, false

}

func day09Part2(input string) any {
	grid := aoc.Map(aoc.Lines(input), func(line string) []rune { return []rune(line) })

	possibilities := buildPossibilities(grid)

	grid, ok := backtrack(grid, possibilities, -1, -1)

	if !ok {
		panic("Something went wrong!")
	}

	printGrid(grid)

	return costToPrint(grid)
}
