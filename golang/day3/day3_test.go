package main

import (
	"testing"
)

const test_input = `#...#
.....
.....
.....
#...#
`

func TestPartOne(t *testing.T) {
	result := part1(test_input)
	expected := 1
	if result != expected {
		t.Errorf("got %d, want %d", result, expected)
	}
}

func TestPartTwo(t *testing.T) {
	result := part2(`#######
#######
#######
#######
#######
#######
#######
`)
	expected := 2
	if result != expected {
		t.Errorf("got %d, want %d", result, expected)
	}
}

func TestPartTwoMore(t *testing.T) {
	result := part2(
		`..#....
....#..
.#....#
...#...
#....#.
..#....
....#..
`)
	expected := 6
	if result != expected {
		t.Errorf("got %d, want %d", result, expected)
	}
}
