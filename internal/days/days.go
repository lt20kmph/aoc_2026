// Package days holds one file per Advent of Code day. Each day file
// registers its solvers from an init function, so the runner can look
// them up by day number without maintaining a central list.
package days

import "fmt"

// Solver computes the answer to one puzzle part. It returns nil for a
// part that has not been solved yet.
type Solver func(input string) any

var solvers = map[int][2]Solver{}

// Register records the part 1 and part 2 solvers for a day. It is called
// from each day file's init function.
func Register(day int, part1, part2 Solver) {
	if day < 1 || day > 25 {
		panic(fmt.Sprintf("days.Register: day %d out of range", day))
	}
	if _, exists := solvers[day]; exists {
		panic(fmt.Sprintf("days.Register: day %d registered twice", day))
	}
	solvers[day] = [2]Solver{part1, part2}
}

// Get returns the registered solvers for a day and reports whether the
// day has been created.
func Get(day int) (part1, part2 Solver, ok bool) {
	s, ok := solvers[day]
	if !ok {
		return nil, nil, false
	}
	return s[0], s[1], true
}
