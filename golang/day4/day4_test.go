package main

import (
	"testing"
)

const test_input = `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???
`

func TestMinimumSlice(t *testing.T) {
	result := minimumSlice("rgbrgbrgbr")
	expected := 3
	if result != expected {
		t.Errorf("got %d, want %d", result, expected)
	}

	result = minimumSlice("?rv")
	expected = 2
	if result != expected {
		t.Errorf("got %d, want %d", result, expected)
	}

	result = minimumSlice("o??v???y")
	expected = 5
	if result != expected {
		t.Errorf("got %d, want %d", result, expected)
	}
}

func TestPartOne(t *testing.T) {
	result := part1(test_input)
	expected := 16
	if result != expected {
		t.Errorf("got %d, want %d", result, expected)
	}
}

func TestPartTwo(t *testing.T) {
	result := part1(test_input)
	expected := 16
	if result != expected {
		t.Errorf("got %d, want %d", result, expected)
	}
}
