package days

import (
	"aoc_2026/internal/aoc"
	"container/heap"
	"slices"
)

// Day 10: https://adventofcode.com/2026/day/10

func init() {
	Register(10, day10Part1, day10Part2)
}

const CRYSTAl rune = '#'
const PATH rune = '.'
const SHELTER rune = 'S'
const ROBOT rune = '@'

type Region struct {
	grid [][]rune
}

func parseInput10(input string) []Region {
	lines := aoc.Lines(input)

	var result []Region

	var grid [][]rune

	for _, line := range lines {
		if line != "" {
			grid = append(grid, []rune(line))
		} else {
			result = append(result, Region{grid: aoc.CopyGrid(grid)})
			grid = [][]rune{}
		}
	}

	result = append(result, Region{grid: grid})

	return result

}

func findStartingPos(region Region, startAt rune) []aoc.Pos {
	var result []aoc.Pos

	for i, row := range region.grid {
		for j, e := range row {
			if e == startAt {
				result = append(result, aoc.Pos{X: i, Y: j})
			}
		}
	}

	return result
}

func nbrs101(p aoc.Pos, region Region) []aoc.Pos {
	var result []aoc.Pos

	i, j := p.X, p.Y

	if slices.Contains([]rune{PATH, SHELTER, ROBOT}, region.grid[i+1][j]) {
		result = append(result, aoc.Pos{X: i + 1, Y: j})
	}
	if slices.Contains([]rune{PATH, SHELTER, ROBOT}, region.grid[i-1][j]) {
		result = append(result, aoc.Pos{X: i - 1, Y: j})
	}
	if slices.Contains([]rune{PATH, SHELTER, ROBOT}, region.grid[i][j+1]) {
		result = append(result, aoc.Pos{X: i, Y: j + 1})
	}
	if slices.Contains([]rune{PATH, SHELTER, ROBOT}, region.grid[i][j-1]) {
		result = append(result, aoc.Pos{X: i, Y: j - 1})
	}

	return result

}

func bfs101(region Region) int {
	startingPos := findStartingPos(region, ROBOT)

	type pos struct {
		p     aoc.Pos
		depth int
	}

	var q []pos

	for _, p := range startingPos {
		q = append(q, pos{p: p, depth: 0})
	}

	visited := make(map[aoc.Pos]bool)

	result := 0

	for len(q) > 0 {
		curr := q[0]
		q = q[1:]

		if region.grid[curr.p.X][curr.p.Y] == SHELTER {
			result += curr.depth
			continue
		}

		for _, nbr := range nbrs101(curr.p, region) {
			if !visited[nbr] {
				visited[nbr] = true
				q = append(q, pos{p: nbr, depth: curr.depth + 1})
			}
		}
	}
	return result
}

func day10Part1(input string) any {
	// Parse the input (aoc.Lines, aoc.MustAtoi, ...) and return the answer.
	//
	regions := parseInput10(input)

	minDists := aoc.Map(regions, bfs101)

	return aoc.Fold(slices.Values(minDists), 1, func(x, y int) int { return x * y })
}

type pos struct {
	ps    [12]aoc.Pos
	depth int
	cost  int
}

type PHeap []pos

func (h PHeap) Len() int           { return len(h) }
func (h PHeap) Less(i, j int) bool { return h[i].cost < h[j].cost }
func (h PHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *PHeap) Push(p any)        { *h = append(*h, p.(pos)) }

func (h *PHeap) Pop() any {
	last := len(*h) - 1
	x := (*h)[last]
	*h = (*h)[:last]
	return x
}

func computeCosts(region Region) map[aoc.Pos]int {

	startingPos := findStartingPos(region, SHELTER)

	result := make(map[aoc.Pos]int)

	type pos struct {
		p     aoc.Pos
		depth int
	}

	var q []pos

	visited := make(map[aoc.Pos]bool)

	for _, p := range startingPos {
		q = append(q, pos{p: p})
		visited[p] = true
	}

	for len(q) > 0 {
		curr := q[0]
		q = q[1:]

		result[curr.p] = curr.depth

		for _, nbr := range nbrs101(curr.p, region) {
			if !visited[nbr] {
				visited[nbr] = true
				q = append(q, pos{p: nbr, depth: curr.depth + 1})
			}
		}
	}

	return result
}

func astar102(region Region) int {
	startingPos := findStartingPos(region, ROBOT)

	costs := computeCosts(region)

	var start pos

	copy(start.ps[:], startingPos)

	h := &PHeap{start}

	heap.Init(h)

	best := make(map[[12]aoc.Pos]int)

	best[start.ps] = 0

	result := 0

	nbrs := func(ps [12]aoc.Pos) [][12]aoc.Pos {
		var result [][12]aoc.Pos

		DIRS := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

		for _, dir := range DIRS {
			var newP [12]aoc.Pos
			for i, p := range ps {
				if p.X == 0 && p.Y == 0 {
					continue
				}
				if slices.Contains([]rune{PATH, SHELTER, ROBOT}, region.grid[p.X+dir[0]][p.Y+dir[1]]) {
					newP[i] = aoc.Pos{X: p.X + dir[0], Y: p.Y + dir[1]}
				} else {
					newP[i] = p
				}
			}
			result = append(result, newP)
		}
		return result
	}

	allRobotsIn := func(ps [12]aoc.Pos) bool {
		for _, r := range ps {
			if r.X == 0 && r.Y == 0 {
				continue
			}
			if region.grid[r.X][r.Y] != SHELTER {
				return false
			}
		}
		return true
	}

	for h.Len() > 0 {
		curr := heap.Pop(h).(pos)

		if curr.depth > best[curr.ps] {
			continue
		}

		if allRobotsIn(curr.ps) {
			result += curr.depth
			break
		}

		for _, nbr := range nbrs(curr.ps) {
			depth := curr.depth + 1
			if prev, ok := best[nbr]; !ok || depth < prev {
				best[nbr] = depth
				cost := 0
				for _, n := range nbr {
					if costs[n] > cost {
						cost = costs[n]
					}
				}
				heap.Push(h, pos{ps: nbr, depth: curr.depth + 1, cost: curr.depth + 1 + cost})
			}
		}
	}

	return result
}

func day10Part2(input string) any {
	regions := parseInput10(input)

	minDists := aoc.Map(regions, astar102)

	return aoc.Fold(slices.Values(minDists), 1, func(x, y int) int { return x * y })
}
