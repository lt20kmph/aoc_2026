package days

import (
	"aoc_2026/internal/aoc"
)

// Day 3: https://adventofcode.com/2026/day/3

func init() {
	Register(3, day03Part1, day03Part2)
}

type Pos struct {
	x, y int
}

func makeTreePos(lines []string) map[Pos]bool {
	treePos := make(map[Pos]bool)
	for i, row := range lines {
		for j, tile := range []rune(row) {
			if tile == '#' {
				treePos[Pos{x: i, y: j}] = true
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
			if !treePos[Pos{x: tp.x + sqSize, y: tp.y}] {
				continue
			}
			if !treePos[Pos{x: tp.x, y: tp.y + sqSize}] {
				continue
			}
			if !treePos[Pos{x: tp.x + sqSize, y: tp.y + sqSize}] {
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
				if !treePos[Pos{x: tp.x + sqX, y: tp.y + sqY}] {
					continue
				}
				if !treePos[Pos{x: tp.x - sqY, y: tp.y + sqX}] {
					continue
				}
				if !treePos[Pos{x: tp.x - sqY + sqX, y: tp.y + sqY + sqX}] {
					continue
				}
				count++
			}
		}
	}
	return count
}
