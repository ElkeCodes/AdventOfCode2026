package day01_test

import (
	"testing"

	"adventofcode2026/days"
	"adventofcode2026/days/day01"
)

var input = days.ReadInput("input.txt")

func TestPart1Examples(t *testing.T) {
	examples := []days.Example{
		{Input: []string{"57",
			"57",
			"55",
			"57",
			"76",
			"78",
			"57",
			"45",
			"43",
			"78",
			"43",
			"76",
			"43",
			"78",
			"57",
			"45",
			"57",
			"76",
			"43",
			"43",
			"76"}, Want: 186276},
	}
	for _, ex := range examples {
		got, err := day01.Part1(ex.Input)
		if err != nil {
			t.Fatalf("Part1() error: %v", err)
		}
		if got != ex.Want {
			t.Errorf("Part1() = %d, want %d", got, ex.Want)
		}
	}
}

func TestPart1Actual(t *testing.T) {
	want := 165807936
	got, err := day01.Part1(input)
	if err != nil {
		t.Fatalf("Part1() error: %v", err)
	}
	if got != want {
		t.Errorf("Part1() = %d, want %d", got, want)
	}
}

func TestPart2Examples(t *testing.T) {
	examples := []days.Example{
		{Input: []string{"57",
			"57",
			"55",
			"57",
			"76",
			"78",
			"57",
			"45",
			"43",
			"78",
			"43",
			"76",
			"43",
			"78",
			"57",
			"45",
			"57",
			"76",
			"43",
			"43",
			"76"}, Want: 193050},
	}
	for _, ex := range examples {
		got, err := day01.Part2(ex.Input)
		if err != nil {
			t.Fatalf("Part2() error: %v", err)
		}
		if got != ex.Want {
			t.Errorf("Part2() = %d, want %d", got, ex.Want)
		}
	}
}

func TestPart2Actual(t *testing.T) {
	want := 302342992
	got, err := day01.Part2(input)
	if err != nil {
		t.Fatalf("Part2() error: %v", err)
	}
	if got != want {
		t.Errorf("Part2() = %d, want %d", got, want)
	}
}
