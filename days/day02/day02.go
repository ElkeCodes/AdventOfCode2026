package day02

import (
	"fmt"
	"strings"
)

const PATTERN = "roygbv"

func Part1(input []string) (int, error) {
	if len(input) == 0 {
		return 0, fmt.Errorf("input must have len > 0, input: %v", input)
	}

	distance := 0
	current := 0
	for _, color := range input[0] {
		newPosition := strings.Index(PATTERN, string(color))
		if newPosition < 0 {
			return 0, fmt.Errorf("invalid color %q", color)
		}

		step := (newPosition - current + len(PATTERN)) % len(PATTERN)
		if step == 0 {
			step = len(PATTERN)
		}
		distance += step
		current = newPosition
	}
	return distance, nil
}

func Rearrange(input string) string {
	occurrences := map[string]int{}
	for _, color := range input {
		occurrences[string(color)]++
	}
	// start at first color in the PATTERN and then work backwards
	// as to create most distance
	const NEW_ORDER := "rvbgyo" 
	result := ""
	for _, color := range NEW_ORDER {
		for i := 0; i < occurrences[string(color)]; i++ {
			result += string(color)
		}
	}
	return result
}

func Part2(input []string) (int, error) {
	if len(input) == 0 {
		return 0, fmt.Errorf("input must have len > 0, input: %v", input)
	}

	distance := 0
	current := 0
	for _, color := range Rearrange(input[0]) {
		newPosition := strings.Index(PATTERN, string(color))
		if newPosition < 0 {
			return 0, fmt.Errorf("invalid color %q", color)
		}

		step := (newPosition - current + len(PATTERN)) % len(PATTERN)
		if step == 0 {
			step = len(PATTERN)
		}
		distance += step
		current = newPosition
	}
	return distance, nil
}
