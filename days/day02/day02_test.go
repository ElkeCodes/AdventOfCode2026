package day02_test

import (
	"testing"

	"adventofcode2026/days"
	"adventofcode2026/days/day02"
)

var input = days.ReadInput("input.txt")

func TestPart1Examples(t *testing.T) {
	examples := []days.Example{
		{Input: []string{"obbvb"}, Want: 16},
		{Input: []string{"roygbv"}, Want: 11},
		{Input: []string{"vbgyor"}, Want: 30},
		{Input: []string{"vvvvvv"}, Want: 35},
	}
	for _, ex := range examples {
		got, err := day02.Part1(ex.Input)
		if err != nil {
			t.Fatalf("Part1() error: %v", err)
		}
		if got != ex.Want {
			t.Errorf("Part1() = %d, want %d", got, ex.Want)
		}
	}
}

func TestPart1Actual(t *testing.T) {
	want := 3559
	got, err := day02.Part1(input)
	if err != nil {
		t.Fatalf("Part1() error: %v", err)
	}
	if got != want {
		t.Errorf("Part1() = %d, want %d", got, want)
	}
}

func TestPart2Examples(t *testing.T) {
	examples := []days.Example{
		{Input: []string{"rybryb"}, Want: 32},
		{Input: []string{"vrvbvg"}, Want: 33},
		{Input: []string{"groovyyoyo"}, Want: 55},
		{Input: []string{"roygbvroygbvroygbv"}, Want: 103},
	}
	for _, ex := range examples {
		got, err := day02.Part2(ex.Input)
		if err != nil {
			t.Fatalf("Part2() error: %v", err)
		}
		if got != ex.Want {
			t.Errorf("Part2() = %d, want %d", got, ex.Want)
		}
	}
}

func TestPart2Actual(t *testing.T) {
	want := 5833
	got, err := day02.Part2(input)
	if err != nil {
		t.Fatalf("Part2() error: %v", err)
	}
	if got != want {
		t.Errorf("Part2() = %d, want %d", got, want)
	}
}
