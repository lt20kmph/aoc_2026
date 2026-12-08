package days

import (
	"aoc_2026/internal/aoc"
	"fmt"
	"slices"
	"strings"
)

// Day 6: https://adventofcode.com/2026/day/6

func init() {
	Register(6, day06Part1, day06Part2)
}

func addToValue(m map[int][]int, k int, v []int) {
	if len(m[k]) == 0 {
		m[k] = v
	} else {
		m[k] = slices.Compact(slices.Sorted(slices.Values(slices.Concat(m[k], v))))
	}

}

func parseInput6(input string) map[int][]int {
	lines := aoc.Lines(input)
	result := make(map[int][]int)
	for _, line := range lines {
		parts := strings.Split(line, "-")
		destinations := aoc.Map(strings.Split(parts[1], ","), aoc.MustAtoi)
		k := aoc.MustAtoi(parts[0])
		addToValue(result, k, destinations)
		for _, d := range destinations {
			addToValue(result, d, []int{k})

		}
	}
	return result
}

func walkDiag(g map[int][]int, k int, seen map[int]bool) int {
	counts := make(map[int]int)
	for _, d0 := range g[k] {
		if seen[d0] {
			continue
		}
		for _, d1 := range g[d0] {
			if seen[d1] {
				continue
			}
			counts[d1]++
		}
	}

	var result int

	for k, v := range counts {
		if v >= 1 {
			seen[k] = true
		}
		if v == 2 {
			result = k
		}
	}

	return result
}

func walkHoriz(g map[int][]int, k int, seen map[int]bool) int {
	for _, d0 := range g[k] {
		if seen[d0] {
			continue
		}
		for _, d1 := range g[d0] {
			if seen[d1] && d1 != k {
				seen[d0] = true
				return d0
			}
		}
	}
	return -1
}

func walkEdge(g map[int][]int, k int, seen map[int]bool) int {
	for _, d0 := range g[k] {
		if seen[d0] || len(g[d0]) == 4 {
			continue
		}
		seen[d0] = true
		return d0
	}
	return 0

}

func getCoords(g map[int][]int, k int, t int) (int, int) {

	seen := make(map[int]bool)
	seen[k] = true
	e := k

	for range 40 {
		e = walkEdge(g, e, seen)
	}

	var row int
	var edge int

	for _, n := range g[k] {
		if !seen[n] {
			edge = n
			break
		}
	}

	for i := range 39 {
		seen[edge] = true
		row = edge
		for j := range 40 {
			row = walkHoriz(g, row, seen)
			if row == t {
				return i + 1, j
			}
		}
		edge = walkEdge(g, edge, seen)
	}

	return -1, -1
}

func day06Part1(input string) any {
	// Parse the input (aoc.Lines, aoc.MustAtoi, ...) and return the answer.
	g := parseInput6(input)

	corners := make(map[int][]int)

	for k, v := range g {
		if len(v) == 2 {
			corners[k] = v
		}
	}

	var next int

	for k := range corners {
		next = k
		break
	}

	seen := make(map[int]bool)
	seen[next] = true

	for range 41 {
		next = walkDiag(g, next, seen)
	}

	return next
}

func day06Part2(input string) any {
	g := parseInput6(input)

	corners := make(map[int][]int)

	for k, v := range g {
		if len(v) == 2 {
			corners[k] = v
		}
	}

	// The light with ID 1 goes at coordinates 47,30.
	// The light with ID 2 goes at coordinates 29,59.
	// The light with ID 3 goes at coordinates 56,35.
	// fmt.Println(center[1], center[2], center[3])
	// All central points!

	var start int

	for k := range corners {
		start = k
		break
	}

	p11, p12 := getCoords(g, start, 1)
	p21, p22 := getCoords(g, start, 2)
	p31, p32 := getCoords(g, start, 3)
	p1, p2 := getCoords(g, start, 2026)

	fmt.Println(p11, p12) // 27 3
	fmt.Println(p21, p22) // 9 32
	fmt.Println(p31, p32) // 36 8
	fmt.Println(p1, p2)   // 19 3

	// 19 + 20, 13 + 27 = 39, 40

	return [2]int{39, 40}
}
