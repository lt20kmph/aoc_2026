package days

import (
	"aoc_2026/internal/aoc"
)

// Day 3: https://adventofcode.com/2026/day/3

func init() {
	Register(3, day03Part1, day03Part2)
}

func makeTreePos(lines []string) map[aoc.Pos]bool {
	treePos := make(map[aoc.Pos]bool)
	for i, row := range lines {
		for j, tile := range []rune(row) {
			if tile == '#' {
				treePos[aoc.Pos{X: i, Y: j}] = true
			}

		}
	}
	return treePos

}

func day03Part1(input string) any {
	// Parse the input (aoc.Lines, aoc.MustAtoi, ...) and return the answer.
	lines := aoc.Lines(input)
	treePos := makeTreePos(lines)
	count := 0
	n := len(lines)
	for sqSize := range n {
		if sqSize == 0 {
			continue
		}

		for tp := range treePos {
			if !treePos[aoc.Pos{X: tp.X + sqSize, Y: tp.Y}] {
				continue
			}
			if !treePos[aoc.Pos{X: tp.X, Y: tp.Y + sqSize}] {
				continue
			}
			if !treePos[aoc.Pos{X: tp.X + sqSize, Y: tp.Y + sqSize}] {
				continue
			}
			count++
		}
	}
	return count
}

// .#.... (1, 0)
// ....#. (4, 1) o + r
// ......
// #..... (0, 3) o + (-r_2, r_1)
// ...#.. (3, 4) o + (-r_2, r_1) + r
// 1, 0 and rotation 3, 1 -> [4, 2

func day03Part2(input string) any {
	// Parse the input (aoc.Lines, aoc.MustAtoi, ...) and return the answer.
	lines := aoc.Lines(input)
	treePos := makeTreePos(lines)
	count := 0
	n := len(lines)
	for sqX := range n {
		for sqY := range n {
			if sqX == 0 {
				continue
			}
			if sqX+sqY > n {
				continue
			}

			for tp := range treePos {
				if !treePos[aoc.Pos{X: tp.X + sqX, Y: tp.Y + sqY}] {
					continue
				}
				if !treePos[aoc.Pos{X: tp.X - sqY, Y: tp.Y + sqX}] {
					continue
				}
				if !treePos[aoc.Pos{X: tp.X - sqY + sqX, Y: tp.Y + sqY + sqX}] {
					continue
				}
				count++
			}
		}
	}
	return count
}
