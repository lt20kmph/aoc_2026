// Package aoc contains the shared scaffolding for these Advent of Code
// solutions: puzzle-input fetching and caching, session-cookie handling,
// and small parsing helpers used across days.
package aoc

import (
	"errors"
	"fmt"
	"io"
	"iter"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Year is the Advent of Code event this repository solves.
const Year = 2026

// userAgent identifies this client to adventofcode.com. The AoC FAQ asks
// automated clients to include contact details, so edit this to something
// that can reach you.
var userAgent = "aoc_2026 Go runner (add your contact info here)"

const (
	// sessionEnv names the environment variable holding the session cookie.
	sessionEnv = "AOC_SESSION"
	// inputDir caches one puzzle input per day, under the repo root.
	inputDir = ".inputs"
)

// RepoRoot is this repository's root directory, derived from the
// compiled-in location of this source file. It lets the runner find
// .inputs/ and .aoc-session no matter which directory it is started
// from (including under `go test`, which changes the working directory).
func RepoRoot() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "."
	}
	// file is <repo>/internal/aoc/aoc.go
	return filepath.Dir(filepath.Dir(filepath.Dir(file)))
}

// Input returns the raw puzzle input for the given day (1..25). The input
// is fetched from adventofcode.com on first request and cached in
// .inputs/, so each day is downloaded at most once.
func Input(day int) (string, error) {
	cache := filepath.Join(RepoRoot(), inputDir, fmt.Sprintf("day%02d.txt", day))
	if b, err := os.ReadFile(cache); err == nil {
		return string(b), nil
	}
	body, err := fetchInput(day)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(cache), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(cache, []byte(body), 0o644); err != nil {
		return "", err
	}
	return body, nil
}

func fetchInput(day int) (string, error) {
	session, err := Session()
	if err != nil {
		return "", err
	}
	url := fmt.Sprintf("https://adventofcode.com/%d/day/%d/input", Year, day)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Cookie", "session="+session)
	req.Header.Set("User-Agent", userAgent)

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("fetching day %d input: %w", day, err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		b, err := io.ReadAll(resp.Body)
		if err != nil {
			return "", err
		}
		return string(b), nil
	case http.StatusNotFound:
		return "", fmt.Errorf("day %d is not available yet (puzzles unlock at midnight EST)", day)
	case http.StatusBadRequest:
		return "", errors.New("adventofcode.com rejected the session cookie; log in again and update AOC_SESSION / .aoc-session")
	default:
		return "", fmt.Errorf("fetching day %d input: HTTP %d %s", day, resp.StatusCode, http.StatusText(resp.StatusCode))
	}
}

// Session returns the adventofcode.com session cookie. It checks the
// AOC_SESSION environment variable first, then .aoc-session in the repo
// root, then ~/.config/aoc/session.
func Session() (string, error) {
	if s := strings.TrimSpace(os.Getenv(sessionEnv)); s != "" {
		return s, nil
	}
	paths := []string{
		filepath.Join(RepoRoot(), ".aoc-session"),
		filepath.Join(os.Getenv("HOME"), ".config", "aoc", "session"),
	}
	for _, path := range paths {
		b, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		if s := strings.TrimSpace(string(b)); s != "" {
			return s, nil
		}
	}
	return "", errors.New(`no Advent of Code session cookie found

Log in at https://adventofcode.com, then copy the value of the "session"
cookie (browser dev tools → application/storage → cookies), and either:

	export AOC_SESSION=<cookie>
	echo <cookie> > .aoc-session    # repo-local, git-ignored`)
}

// Lines splits a puzzle input into lines, dropping a single trailing
// newline. Blank lines inside the input are preserved; an empty input
// yields nil.
func Lines(input string) []string {
	input = strings.TrimSuffix(input, "\n")
	if input == "" {
		return nil
	}
	return strings.Split(input, "\n")
}

// MustAtoi parses an int from s, trimming surrounding whitespace. It
// panics on malformed input, which is what you want when parsing known
// puzzle data.
func MustAtoi(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		panic(fmt.Sprintf("aoc.MustAtoi(%q): %v", s, err))
	}
	return n
}

// Map helper function
func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, len(xs))
	for i, v := range xs {
		out[i] = f(v)
	}
	return out
}

// Fold helper function
func Fold[T any](xs iter.Seq[T], zero T, add func(T, T) T) T {
	total := zero
	for x := range xs {
		total = add(total, x)
	}
	return total
}

type Pos struct {
	X, Y int
}

func CopyGrid(grid [][]rune) [][]rune {
	result := [][]rune{}
	for _, row := range grid {
		result = append(result, slices.Clone(row))
	}
	return result
}
