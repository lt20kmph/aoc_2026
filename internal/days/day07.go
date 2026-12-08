package days

import (
	"aoc_2026/internal/aoc"
	"fmt"
	"math"
	"regexp"
	"slices"
)

// Day 7: https://adventofcode.com/2026/day/7
var atRe = regexp.MustCompile(`^(\w+) is at ([-+]?\d+),([-+]?\d+)`)
var coordRe = regexp.MustCompile(`^(\w+) is ([-+]?\d+),([-+]?\d+) from (\w+)$`)
var betweenRe = regexp.MustCompile(`^(\w+) is between (\w+) and (\w+)$`)

func init() {
	Register(7, day07Part1, day07Part2)
}

type From struct {
	p    aoc.Pos
	deps []string
}

type Between struct {
	deps []string
}

func isKnown(knownPos map[string]aoc.Pos, v string) bool {
	_, ok := knownPos[v]
	return ok
}

func parseInput7(input string) (map[string]aoc.Pos, map[string][]From, map[string][]Between) {
	lines := aoc.Lines(input)
	knownPos := make(map[string]aoc.Pos)
	froms := make(map[string][]From)
	betweens := make(map[string][]Between)

	for _, line := range lines {
		if m := coordRe.FindStringSubmatch(line); m != nil {
			subj := m[1]
			dx, dy := aoc.MustAtoi(m[2]), aoc.MustAtoi(m[3])
			dep := m[4]
			froms[subj] = append(froms[subj], From{p: aoc.Pos{X: dx, Y: dy}, deps: []string{dep}})

		} else if m := betweenRe.FindStringSubmatch(line); m != nil {
			subj, depA, depB := m[1], m[2], m[3]
			betweens[subj] = append(betweens[subj], Between{deps: []string{depA, depB}})

		} else if m := atRe.FindStringSubmatch(line); m != nil {
			subj := m[1]
			dx, dy := aoc.MustAtoi(m[2]), aoc.MustAtoi(m[3])
			knownPos[subj] = aoc.Pos{X: dx, Y: dy}

		} else {
			panic("unrecognized line: " + line)

		}
	}
	return knownPos, froms, betweens
}

func day07Part1(input string) any {
	knownPos, froms, betweens := parseInput7(input)

	var neededForShovel []string

	visited := make(map[string]bool)

	shovel := "SHOVEL"

	neededForShovel = append(neededForShovel, shovel)
	visited[shovel] = true

	var q []string

	q = append(q, shovel)

	for len(q) > 0 {
		curr := q[0]
		q = q[1:]
		for _, nbr := range slices.Concat(
			slices.Concat(aoc.Map(betweens[curr], func(a Between) []string { return a.deps })...),
			slices.Concat(aoc.Map(froms[curr], func(a From) []string { return a.deps })...),
		) {
			if !visited[nbr] {
				neededForShovel = append(neededForShovel, nbr)
				visited[nbr] = true
				q = append(q, nbr)
			}
		}
	}

	neededForShovel = slices.DeleteFunc(neededForShovel, func(subj string) bool {
		return isKnown(knownPos, subj)
	})

	for len(neededForShovel) > 0 {
		var toRemove []string
		for _, subj := range neededForShovel {
			if len(betweens[subj]) > 0 {
				bDeps := betweens[subj][0].deps
				if len(bDeps) == 2 {
					if isKnown(knownPos, bDeps[0]) && isKnown(knownPos, bDeps[1]) {
						knownPos[subj] = aoc.Pos{X: (knownPos[bDeps[0]].X + knownPos[bDeps[1]].X) / 2, Y: (knownPos[bDeps[0]].Y + knownPos[bDeps[1]].Y) / 2}
						toRemove = append(toRemove, subj)
					}
				}
			}
			if len(froms[subj]) > 0 {
				fDeps := froms[subj][0].deps
				if len(fDeps) == 1 {
					fDep := fDeps[0]
					if isKnown(knownPos, fDep) {
						knownPos[subj] = aoc.Pos{X: knownPos[fDep].X + froms[subj][0].p.X, Y: knownPos[fDep].Y + froms[subj][0].p.Y}
						toRemove = append(toRemove, subj)
					}
				}
			}
		}
		neededForShovel = slices.DeleteFunc(neededForShovel, func(subj string) bool {
			return slices.Contains(toRemove, subj)
		})
	}

	return fmt.Sprintf("%v,%v", knownPos[shovel].X, knownPos[shovel].Y)
}

type Extend struct {
	deps []string
}

func solveLinear(knownPos map[string]aoc.Pos, froms map[string][]From, betweens map[string][]Between, unknowns []string) (rank, m int, floatSol map[string][2]float64) {
	idx := make(map[string]int, len(unknowns))
	for i, s := range unknowns {
		idx[s] = i
	}
	n := len(unknowns)
	floatSol = make(map[string][2]float64)

	type eqn struct {
		coefs  map[int]float64
		rx, ry float64
	}
	var eqns []eqn

	add := func(e *eqn, name string, c float64) {
		if i, ok := idx[name]; ok {
			e.coefs[i] += c
		} else if p, ok := knownPos[name]; ok {
			e.rx -= c * float64(p.X)
			e.ry -= c * float64(p.Y)
		}
	}

	for subj, fs := range froms {
		for _, f := range fs {
			e := eqn{coefs: make(map[int]float64), rx: float64(f.p.X), ry: float64(f.p.Y)}
			add(&e, subj, 1)
			add(&e, f.deps[0], -1)
			if len(e.coefs) > 0 {
				eqns = append(eqns, e)
			}
		}
	}
	for subj, bs := range betweens {
		for _, b := range bs {
			e := eqn{coefs: make(map[int]float64)}
			add(&e, subj, 2)
			add(&e, b.deps[0], -1)
			add(&e, b.deps[1], -1)
			if len(e.coefs) > 0 {
				eqns = append(eqns, e)
			}
		}
	}

	m = len(eqns)
	A := make([]float64, m*n)
	bx := make([]float64, m)
	by := make([]float64, m)
	for r, e := range eqns {
		for c, v := range e.coefs {
			A[r*n+c] = v
		}
		bx[r], by[r] = e.rx, e.ry
	}

	pivotRow := make([]int, n)
	for c := range pivotRow {
		pivotRow[c] = -1
	}
	rank = 0
	for col := 0; col < n && rank < m; col++ {
		p := rank
		for r := rank; r < m; r++ {
			if math.Abs(A[r*n+col]) > math.Abs(A[p*n+col]) {
				p = r
			}
		}
		if math.Abs(A[p*n+col]) < 1e-7 {
			continue
		}
		if p != rank {
			for k := col; k < n; k++ {
				A[p*n+k], A[rank*n+k] = A[rank*n+k], A[p*n+k]
			}
			bx[p], bx[rank] = bx[rank], bx[p]
			by[p], by[rank] = by[rank], by[p]
		}
		for r := 0; r < m; r++ {
			if r == rank {
				continue
			}
			f := A[r*n+col] / A[rank*n+col]
			if f == 0 {
				continue
			}
			for k := col; k < n; k++ {
				A[r*n+k] -= f * A[rank*n+k]
			}
			bx[r] -= f * bx[rank]
			by[r] -= f * by[rank]
		}
		pivotRow[col] = rank
		rank++
	}

	for c, r := range pivotRow {
		if r < 0 {
			continue
		}
		fx := bx[r] / A[r*n+c]
		fy := by[r] / A[r*n+c]
		floatSol[unknowns[c]] = [2]float64{fx, fy}
		knownPos[unknowns[c]] = aoc.Pos{
			X: int(math.Round(fx)),
			Y: int(math.Round(fy)),
		}
	}
	return rank, m, floatSol
}

func day07Part2(input string) any {
	// x is between a and b // a ----- x ----- b => x = a + b / 2
	// x and b known => a = 2x - b
	// x and a known => b = 2x - a
	knownPos, froms, betweens := parseInput7(input)

	extends := make(map[string][]Extend)

	_ = knownPos

	for k, bs := range betweens {
		for _, b := range bs {
			extends[b.deps[0]] = append(extends[b.deps[0]], Extend{deps: []string{k, b.deps[1]}})
			extends[b.deps[1]] = append(extends[b.deps[1]], Extend{deps: []string{k, b.deps[0]}})
		}
	}

	for k, fs := range froms {
		for _, f := range fs {
			froms[f.deps[0]] = append(froms[f.deps[0]], From{p: aoc.Pos{X: -f.p.X, Y: -f.p.Y}, deps: []string{k}})
		}
	}

	var neededForX []string

	x := "X"

	visited := make(map[string]bool)

	neededForX = append(neededForX, x)
	visited[x] = true

	var q []string

	q = append(q, x)

	for len(q) > 0 {
		n := len(q)
		curr := q[n-1]
		q = q[:n-1]
		var visitedHere []string
		for _, nbr := range slices.Concat(
			slices.Concat(aoc.Map(betweens[curr], func(a Between) []string { return a.deps })...),
			slices.Concat(aoc.Map(froms[curr], func(a From) []string { return a.deps })...),
			slices.Concat(aoc.Map(extends[curr], func(a Extend) []string { return a.deps })...),
		) {

			if !visited[nbr] {
				visitedHere = append(visitedHere, nbr)
				neededForX = append(neededForX, nbr)
				q = append(q, nbr)
			}
		}

		for _, v := range visitedHere {
			visited[v] = true
		}

	}

	neededForX = slices.DeleteFunc(neededForX, func(subj string) bool {
		return isKnown(knownPos, subj)
	})

	neededForX = slices.Compact(slices.Sorted(slices.Values(neededForX)))

	for len(neededForX) > 0 {
		var toRemove []string
		for _, subj := range neededForX {
			bs := betweens[subj]
			fs := froms[subj]
			es := extends[subj]
			for _, f := range fs {
				fDeps := f.deps
				if len(fDeps) == 1 {
					fDep := fDeps[0]
					if isKnown(knownPos, fDep) {
						knownPos[subj] = aoc.Pos{X: knownPos[fDep].X + f.p.X, Y: knownPos[fDep].Y + f.p.Y}
						toRemove = append(toRemove, subj)
					}
				}

			}
			for _, b := range bs {
				bDeps := b.deps
				if len(bDeps) == 2 {
					if isKnown(knownPos, bDeps[0]) && isKnown(knownPos, bDeps[1]) {
						knownPos[subj] = aoc.Pos{X: (knownPos[bDeps[0]].X + knownPos[bDeps[1]].X) / 2, Y: (knownPos[bDeps[0]].Y + knownPos[bDeps[1]].Y) / 2}
						toRemove = append(toRemove, subj)
					}
				}
			}
			for _, e := range es {
				eDeps := e.deps
				if len(eDeps) == 2 {
					if isKnown(knownPos, eDeps[0]) && isKnown(knownPos, eDeps[1]) {
						knownPos[subj] = aoc.Pos{X: 2*knownPos[eDeps[0]].X - knownPos[eDeps[1]].X, Y: 2*knownPos[eDeps[0]].Y - knownPos[eDeps[1]].Y}
						toRemove = append(toRemove, subj)
					}
				}

			}
		}
		if len(toRemove) == 0 {
			break
		}
		neededForX = slices.DeleteFunc(neededForX, func(subj string) bool {
			return slices.Contains(toRemove, subj)
		})
	}

	_, _, floatSol := solveLinear(knownPos, froms, betweens, neededForX)

	return fmt.Sprintf("%v,%v", floatSol[x][0], floatSol[x][1])
}
