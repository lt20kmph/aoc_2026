# Advent of Code 2026 — Go

Solutions for [Advent of Code 2026](https://adventofcode.com/2026), one
file per day in `internal/days/`, run through a small CLI.

## Setup

1. **Go toolchain** — installed at `~/.local/go` (PATH line already added
   to `~/.zshrc`; open a new terminal or run `source ~/.zshrc`).
2. **Session cookie** — log in at adventofcode.com, copy the value of
   your browser's `session` cookie (dev tools → application/storage →
   cookies), then:

   ```sh
   echo '<cookie>' > .aoc-session   # repo-local, git-ignored
   ```

   or `export AOC_SESSION='<cookie>'` in your shell rc.

## Daily loop

```sh
go run ./cmd/aoc -new 5        # scaffold day 5 (skip if it exists)
$EDITOR internal/days/day05.go # solve — aoc.Lines / aoc.MustAtoi help
go run ./cmd/aoc 5             # fetch input once (cached), run both parts
go run ./cmd/aoc 5 -p 2        # part 2 only
go run ./cmd/aoc 5 -in .inputs/example05.txt   # run against the sample input
```

Optional: `alias aoc='go run ./cmd/aoc'`.

## Layout

```
cmd/aoc/          runner: day lookup, input fetch + cache, timing
internal/aoc/     shared helpers: Input, Lines, MustAtoi, Session
internal/days/    one file per day, registers itself via init()
.inputs/          cached puzzle inputs (git-ignored)
.aoc-session      session cookie (git-ignored)
```

## Conventions

- A day returns `nil` until solved; the runner prints `(not solved yet)`.
- Inputs are downloaded once and cached in `.inputs/`; the runner never
  re-fetches, following the AoC etiquette in the event's about/FAQ.
- The fetch sends a `User-Agent` identifying this tool; edit `userAgent`
  in `internal/aoc/aoc.go` to include your own contact info.
- Keep each day self-contained; grow `internal/aoc` with helpers
  (grids, graph search, math) only once more than one day needs them.
