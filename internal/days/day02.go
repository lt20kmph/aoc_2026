package days

import (
	"slices"
	"strings"
)

// Day 2: https://adventofcode.com/2026/day/2

func init() {
	Register(2, day02Part1, day02Part2)
}

const cycle = "roygbv"

func mkDists() map[rune]map[rune]int {
	dists := make(map[rune]map[rune]int)
	for i0, b0 := range cycle {
		if dists[b0] == nil {
			dists[b0] = make(map[rune]int)
		}
		for i1, b1 := range cycle {
			if i1 > i0 {
				dists[b0][b1] = i1 - i0
			} else {
				dists[b0][b1] = 6 + i1 - i0
			}
		}
	}
	return dists
}

var dists map[rune]map[rune]int = mkDists()

func distToNext(c0 rune, c1 rune) int {
	return dists[c0][c1]
}

func day02(input string) int {
	runes := []rune(input)
	sum := 0
	curr := 'r'
	for _, v := range runes {
		sum += distToNext(curr, v)
		curr = v
	}
	return sum
}

func day02Part1(input string) any {
	return day02(input)
}

func day02Part2(input string) any {
	input = strings.TrimSuffix(input, "\n")
	runes := []rune(input)
	seen := map[rune]int{}
	uniq := make([]rune, 0, len(runes))

	for _, v := range runes {
		if seen[v] == 0 {
			seen[v] = 1
			uniq = append(uniq, v)
		} else {
			seen[v]++
		}
	}

	curr := 'r'
	order := make([]rune, 0, len(uniq))

	n := len(uniq)

	for range n {
		order = append(order, curr)
		uniq = slices.DeleteFunc(uniq, func(a rune) bool {
			return (a == curr)
		})
		if len(uniq) > 0 {
			curr = slices.MaxFunc(uniq, func(a, b rune) int {
				return distToNext(curr, a) - distToNext(curr, b)
			})
		}
	}

	new_program := make([]rune, 0, len(runes))

	for _, v := range order {
		nv := seen[v]
		for range nv {
			new_program = append(new_program, v)
		}

	}

	return day02(string(new_program))
}
