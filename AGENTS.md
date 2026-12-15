# Repository Guidelines

## Project Structure

This Go module contains Advent of Code 2026 solutions. The root `main.go` reads puzzle inputs, calls the public wrappers in `days/days.go` for solvers in `days/internal/dayN/`, and prints both answers for each day. The `matrix/` package provides shared integer grid operations. Tests live alongside the code they exercise.

## Build and Development

Use Go 1.27.4 or newer, as specified in `go.mod`. Run these commands from the repository root so the runner can resolve relative input paths.

- `go build ./...` compiles all packages. If Git metadata is unavailable, use `go build -buildvcs=false ./...`.
- `go run .` runs every registered day. Use `go run . -day 6` to run Day 6 alone. Use `go run -buildvcs=false .` with incomplete Git metadata.
- `go test ./...` runs all solver and matrix tests.
- `go test ./days/internal/day6 -run '^TestDay6P2$'` runs only the Day 6 part two test.

## Adding a Day

For Day 7, create `days/internal/day7/day7.go` and place the puzzle input in `inputs/day7.txt`. Day 1 uses the older filename `inputs/day1p1.txt`. Implement `day7.Solve(input string)` returning both answers and expose it through `SolveDay7` in `days/days.go`. Add a case to `solve` and update `lastDay` in `main.go`. Keep file reading in `main.go` and pass the input string to each solver. Print the answers with distinct labels such as `d7p1:` and `d7p2:`.

## Coding Style and Testing

Use tabs for indentation and run `gofmt -w` on changed Go files. Keep day-specific helpers unexported.

Use Go’s standard `testing` package. Group both parts in `days/internal/day7/day7_test.go` or split them into `day7p1_test.go` and `day7p2_test.go`. Name tests `TestDay7` and `TestDay7P2`. Include small inline examples with known answers and report expected and actual values on failure. No coverage threshold is configured.

## Commits and Pull Requests

Git history was unavailable in this checkout. As a suggested convention, use short imperative subjects such as `Add Day 7 part two solver`. In pull requests, identify the affected day and part, summarize the approach, and list the tests run.
