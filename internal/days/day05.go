package days

import (
	"aoc_2026/internal/aoc"
	"fmt"
	"maps"
	"strconv"
	"strings"
)

// Day 5: https://adventofcode.com/2026/day/5

func init() {
	Register(5, day05Part1, day05Part2)
}

func oct(v int) int {
	o := fmt.Sprintf("%o", v)
	return aoc.MustAtoi(o)
}

func mul7(v int) int {
	return v * 7
}

func pushr(v int, s string) int {
	u := strconv.Itoa(v)
	u = u + s
	return aoc.MustAtoi(u)
}

func append4(v int) int {
	return pushr(v, "4")
}

func replace(v int, from string, to string) int {
	s := strconv.Itoa(v)
	s = strings.ReplaceAll(s, from, to)
	return aoc.MustAtoi(s)
}

func replace03(v int) int {
	return replace(v, "0", "3")
}

func append9(v int) int {
	return pushr(v, "9")
}

func mul6(v int) int {
	return v * 6
}

func replace19(v int) int {
	return replace(v, "1", "9")
}

func div3(v int) int {
	return v / 3
}

func bksp(v int) int {
	s := strconv.Itoa(v)
	rs := []rune(s)
	n := len(rs)
	if n <= 1 {
		return 0
	}
	return aoc.MustAtoi(string(rs[:n-1]))
}

var ops = [...]func(int) int{
	oct,
	mul7,
	append4,
	replace03,
	append9,
	mul6,
	replace19,
	div3,
	bksp,
}

// [9] [*9] [/2] [1->9] [oct] [bksp]
func mul9(v int) int {
	return v * 9
}

func div2(v int) int {
	return v / 2
}

// Easier just to hardcode the functions here...
var testOps = [...]func(int) int{
	append9,
	mul9,
	div2,
	replace19,
	oct,
	bksp,
}

func day05Part1(_ string) any {
	visited := make(map[int]bool)
	visited[0] = true
	var q = [][2]int{{0, 0}}

	for len(q) > 0 {
		curr := q[0]
		q = q[1:]
		for _, op := range ops {
			next := op(curr[0])
			if !visited[next] && curr[1] <= 2 {
				visited[next] = true
				q = append(q, [2]int{next, curr[1] + 1})
			}
		}
	}

	return aoc.Fold(maps.Keys(visited), 0, func(a, b int) int { return a + b })
}

func isMoreThan4Digits(v int) bool {
	return v/10000 > 0

}

func day05Part2(_ string) any {
	visited := make(map[int]bool)
	visited[0] = true
	var q = []int{0}

	for len(q) > 0 {
		curr := q[0]
		q = q[1:]
		for _, op := range ops {
			next := op(curr)
			if !visited[next] && !isMoreThan4Digits(next) {
				visited[next] = true
				q = append(q, next)
			}
		}
	}

	return aoc.Fold(maps.Keys(visited), 0, func(a, b int) int { return a + b })
}
