// Command aoc runs Advent of Code 2026 solutions and scaffolds new days.
//
// Usage:
//
//	aoc              run today's puzzle (or the latest day created)
//	aoc 5            run day 5
//	aoc 5 -p 2       run only part 2 of day 5
//	aoc 5 -in FILE   run day 5 against a custom input file
//	aoc -new 6       create internal/days/day06.go
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"aoc_2026/internal/aoc"
	"aoc_2026/internal/days"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "aoc:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("aoc", flag.ExitOnError)
	fs.Usage = usage
	part := fs.Int("p", 0, "run only this part (1 or 2)")
	newDay := fs.Int("new", 0, "create the source file for this day")
	inputPath := fs.String("in", "", "read the puzzle input from this file instead of the cached one")

	// The flag package stops at the first positional argument, so `aoc 5
	// -p 2` would silently ignore the flags. Parse in a loop instead,
	// taking the first leftover argument as the day and resuming after it.
	dayArg := ""
	for parsed := args; ; parsed = fs.Args()[1:] {
		fs.Parse(parsed)
		rest := fs.Args()
		if len(rest) > 0 {
			if dayArg != "" {
				return fmt.Errorf("unexpected argument %q", rest[0])
			}
			dayArg = rest[0]
		}
		if len(rest) <= 1 {
			break
		}
	}

	if *newDay != 0 {
		if dayArg != "" {
			return fmt.Errorf("cannot combine -new with a day argument")
		}
		return createDay(*newDay)
	}
	if *part != 0 && *part != 1 && *part != 2 {
		return fmt.Errorf("-p must be 1 or 2")
	}

	day := currentDay()
	if dayArg != "" {
		d, err := strconv.Atoi(dayArg)
		if err != nil || d < 1 || d > 25 {
			return fmt.Errorf("day must be a number between 1 and 25")
		}
		day = d
	}
	if day == 0 {
		return fmt.Errorf("nothing to run yet; start a day with: aoc -new <day>")
	}
	return runDay(day, *part, *inputPath)
}

// currentDay picks the default day to run: today's date during the event,
// otherwise the highest day that has been created.
func currentDay() int {
	now := time.Now()
	if now.Month() == time.December && now.Year() == aoc.Year {
		if d := now.Day(); d <= 25 {
			return d
		}
		return 25
	}
	for d := 25; d >= 1; d-- {
		if _, _, ok := days.Get(d); ok {
			return d
		}
	}
	return 0
}

func runDay(day, part int, inputPath string) error {
	part1, part2, ok := days.Get(day)
	if !ok {
		return fmt.Errorf("day %d has no source file; create it with: aoc -new %d", day, day)
	}

	input, err := loadInput(day, inputPath)
	if err != nil {
		return err
	}

	fmt.Printf("day %02d\n", day)
	parts := []struct {
		n     int
		solve days.Solver
	}{{1, part1}, {2, part2}}
	for _, p := range parts {
		if part != 0 && part != p.n {
			continue
		}
		if p.solve == nil {
			fmt.Printf("  part %d: (no solver registered)\n", p.n)
			continue
		}
		start := time.Now()
		answer := p.solve(input)
		elapsed := time.Since(start)
		text := "(not solved yet)"
		if answer != nil {
			text = fmt.Sprint(answer)
		}
		fmt.Printf("  part %d: %s  (%v)\n", p.n, text, elapsed)
	}
	return nil
}

func loadInput(day int, inputPath string) (string, error) {
	if inputPath != "" {
		b, err := os.ReadFile(inputPath)
		if err != nil {
			return "", err
		}
		return string(b), nil
	}
	return aoc.Input(day)
}

// dayTemplate is the source file written by `aoc -new`. {{DAY}} is
// replaced with the day number, {{DAYPAD}} with its zero-padded form.
const dayTemplate = `package days

// Day {{DAY}}: https://adventofcode.com/2026/day/{{DAY}}

func init() {
	Register({{DAY}}, day{{DAYPAD}}Part1, day{{DAYPAD}}Part2)
}

func day{{DAYPAD}}Part1(input string) any {
	// Parse the input (aoc.Lines, aoc.MustAtoi, ...) and return the answer.
	return nil // replace with the part 1 answer
}

func day{{DAYPAD}}Part2(input string) any {
	return nil // replace with the part 2 answer
}
`

func createDay(day int) error {
	if day < 1 || day > 25 {
		return fmt.Errorf("day must be between 1 and 25")
	}
	path := filepath.Join(aoc.RepoRoot(), "internal", "days", fmt.Sprintf("day%02d.go", day))
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("%s already exists", path)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	src := strings.NewReplacer(
		"{{DAY}}", strconv.Itoa(day),
		"{{DAYPAD}}", fmt.Sprintf("%02d", day),
	).Replace(dayTemplate)
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		return err
	}
	fmt.Printf("created %s\nday %d puzzle: https://adventofcode.com/%d/day/%d\n", path, day, aoc.Year, day)
	return nil
}

func usage() {
	fmt.Fprintf(os.Stderr, `aoc — Advent of Code %d runner

Usage:

  aoc              run today's puzzle (or the latest day created)
  aoc <day>        run that day's puzzle
  aoc <day> -p 2   run only part 2
  aoc <day> -in F  run with input file F instead of the cached puzzle input
  aoc -new <day>   create internal/days/day<NN>.go

Puzzle inputs are fetched once using the session cookie (AOC_SESSION
env var or .aoc-session file) and cached in .inputs/.
`, aoc.Year)
}
