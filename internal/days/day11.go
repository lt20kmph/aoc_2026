package days

import (
	"aoc_2026/internal/aoc"
	"regexp"
	"slices"
)

// Day 11: https://adventofcode.com/2026/day/11

var plus = regexp.MustCompile(`^acc = acc \+ ([+-]?\w+)$`)
var plusCond = regexp.MustCompile(`^acc = acc \+ ([+-]?\w+) if acc ([<>]) ([+-]?\w+)$`)
var minus = regexp.MustCompile(`^acc = ([+-]?\w+) - acc$`)
var minusCond = regexp.MustCompile(`^acc = ([+-]?\w+) - acc if acc ([<>]) ([+-]?\w+)$`)

type Cond struct {
	direction rune
	b         int
}

type Op11 struct {
	sign rune
	b    int
	cond *Cond
}

const LT rune = '<'
const GT rune = '>'
const PLUS rune = '+'
const MINUS rune = '-'

func parseInput11(input string) []Op11 {
	lines := aoc.Lines(input)

	var result []Op11

	for _, line := range lines {
		if m := plus.FindStringSubmatch(line); m != nil {
			b := aoc.MustAtoi(m[1])
			result = append(result, Op11{b: b, sign: PLUS})
		} else if m := plusCond.FindStringSubmatch(line); m != nil {
			b := aoc.MustAtoi(m[1])
			cond := Cond{b: aoc.MustAtoi(m[3]), direction: []rune(m[2])[0]}
			result = append(result, Op11{b: b, cond: &cond})
		} else if m := minus.FindStringSubmatch(line); m != nil {
			b := aoc.MustAtoi(m[1])
			result = append(result, Op11{b: b, sign: MINUS})
		} else if m := minusCond.FindStringSubmatch(line); m != nil {
			b := aoc.MustAtoi(m[1])
			cond := Cond{b: aoc.MustAtoi(m[3]), direction: []rune(m[2])[0]}
			result = append(result, Op11{b: b, sign: MINUS, cond: &cond})
		} else {
			panic("unrecognized line: " + line)

		}
	}
	return result
}

func init() {
	Register(11, day11Part1, day11Part2)
}

func applyOp(op Op11, acc int) int {
	if op.cond != nil {
		if op.cond.direction == GT && acc <= op.cond.b {
			return acc
		}
		if op.cond.direction == LT && acc >= op.cond.b {
			return acc
		}
	}

	if op.sign == MINUS {
		acc = acc * -1
	}

	return acc + op.b
}

func fromNum(ops []Op11, n int, acc int) int {
	var result int
	if n >= len(ops) {
		result = acc
	} else {
		result = fromNum(ops, n+1, applyOp(ops[n], acc))
	}
	return result
}

func day11Part1(input string) any {
	// Parse the input (aoc.Lines, aoc.MustAtoi, ...) and return the answer.
	ops := parseInput11(input)
	acc := 2026
	return fromNum(ops, 0, acc)
}

func applyOpInv(op Op11, interval [2]int) [][2]int {

	var baseResult [2]int

	if op.sign == MINUS {
		baseResult = [2]int{-interval[0] + op.b, -interval[1] + op.b}
	} else {
		baseResult = [2]int{interval[0] - op.b, interval[1] - op.b}
	}

	baseResult[0], baseResult[1] = min(baseResult[0], baseResult[1]), max(baseResult[0], baseResult[1])

	// for baseResult we did hit the conditon so need to intersect with conditon == true

	// We get another way to reach the target by not applying condition
	// so we need to intersect interval with negative of condition

	if op.cond != nil && op.cond.direction == LT {
		baseResult[1] = min(baseResult[1], op.cond.b+1)
		interval[0] = max(interval[0], op.cond.b)
	} else if op.cond != nil && op.cond.direction == GT {
		baseResult[0] = max(baseResult[0], op.cond.b+1)
		interval[1] = min(interval[1], op.cond.b)
	}

	result := [][2]int{baseResult}

	if op.cond != nil {
		result = append(result, interval)
	}

	return result

}

func combineIntervals(intervals [][2]int) [][2]int {
	intervals = slices.DeleteFunc(intervals, func(a [2]int) bool {
		return a[1]-a[0] < 0
	})
	if len(intervals) == 0 {
		return intervals
	}
	slices.SortFunc(intervals, func(a, b [2]int) int {
		if a[0] > b[0] {
			return 1
		} else if a[0] == b[0] {
			return 0
		} else {
			return -1
		}
	})

	merged := [][2]int{}

	merged = append(merged, intervals[0])

	for _, interval := range intervals[1:] {
		n := len(merged)
		if interval[0] <= merged[n-1][1]+1 {
			merged[n-1][1] = max(interval[1], merged[n-1][1])
		} else {
			merged = append(merged, interval)
		}
	}

	return merged
}

func day11Part2(input string) any {
	var result [][2]int
	ops := parseInput11(input)
	n := len(ops)

	result = append(result, [2]int{2026, 2026})

	for i := range n {
		var newResult [][2]int

		for _, interval := range result {
			intervals := applyOpInv(ops[n-i-1], interval)

			for _, u := range intervals {
				newResult = append(newResult, u)
			}
		}
		result = combineIntervals(newResult)
	}
	return aoc.Fold(
		slices.Values(
			aoc.Map(result,
				func(i [2]int) int { return i[1] - i[0] + 1 },
			)),
		0,
		func(a, b int) int { return a + b },
	)
}
