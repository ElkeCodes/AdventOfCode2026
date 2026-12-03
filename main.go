package main

import (
	"fmt"
	"io"
	"os"

	"adventofcode2026/days"
	"adventofcode2026/days/day01"
	"adventofcode2026/days/day02"
	"adventofcode2026/days/day03"
)

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

type solver func([]string) (int, error)

func run(out io.Writer) error {
	days := [][2]solver{
		{day01.Part1, day01.Part2},
		{day02.Part1, day02.Part2},
		{day03.Part1, day03.Part2},
	}
	return runDays(days, out)
}

func runDays(solvers [][2]solver, out io.Writer) error {
	for i, parts := range solvers {
		day := i + 1
		inputPath := fmt.Sprintf("days/day%02d/input.txt", day)
		input, err := days.ReadInputLines(inputPath)
		if err != nil {
			return fmt.Errorf("day %02d read input: %w", day, err)
		}
		for j, solve := range parts {
			part := j + 1
			answer, err := solve(input)
			if err != nil {
				return fmt.Errorf("day %02d part %d: %w", day, part, err)
			}
			if _, err := fmt.Fprintf(out, "Day %02d part %d: %d\n", day, part, answer); err != nil {
				return fmt.Errorf("day %02d part %d write answer: %w", day, part, err)
			}
		}
	}
	return nil
}
