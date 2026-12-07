package main

import (
	"testing"
)

const test_input = ``

func TestPartOne(t *testing.T) {
	result := part1(test_input)
	expected := 0
	if result != expected {
		t.Errorf("got %d, want %d", result, expected)
	}
}

func TestPartTwo(t *testing.T) {
	result := part2(test_input)
	expected := 0
	if result != expected {
		t.Errorf("got %d, want %d", result, expected)
	}
}
