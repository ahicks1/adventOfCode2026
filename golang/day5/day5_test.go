package main

import (
	"testing"
)

const test_input = `[9] [*9] [/2] [1->9] [oct] [bksp]`

func TestApplyButton(t *testing.T) {
	type testCase struct {
		num      int
		button   string
		expected int
	}
	testCases := []testCase{
		{3, "[4]", 34},
		{432, "[4]", 4324},
		{3, "[*4]", 12},
		{12, "[/4]", 3},
		{545452, "[5->1]", 141412},
		{123, "[oct]", 173},
		{123, "[bksp]", 12},
	}

	for _, c := range testCases {
		result := applyButton(c.num, c.button)
		if result != c.expected {
			t.Errorf("got %d, want %d", result, c.expected)
		}
	}
}

func TestPartOne(t *testing.T) {
	result := part1(test_input)
	expected := 4268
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
