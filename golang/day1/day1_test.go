package main

import (
	"testing"
)

const test_input = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

func TestPartOne(t *testing.T) {
	result := part1(test_input)
	if result != 186276 {
		t.Errorf("got %d, want %d", result, 186276)
	}
}
