package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
)

func main() {
	data, _ := os.ReadFile("input.txt")
	fmt.Println("Part 1:")
	fmt.Println(part1(string(data)))
	fmt.Println("Part 2:")
	fmt.Println(part2(string(data)))

}

func floored_mod(a, b int) int {
	return (a%b + b) % b
}

const order = "roygbv"

func getDist(start, end rune) int {
	sI := strings.IndexRune(order, start)
	eI := strings.IndexRune(order, end)
	dist := floored_mod(eI-sI, len(order))
	if dist == 0 {
		return 6
	}
	return dist
}

func part1(input string) int {
	prev := 'r'
	total := 0
	for _, r := range strings.TrimSpace(input) {
		total += getDist(prev, r)
		prev = r
	}
	return total
}

const sort_order = "rvbgyo"
func part2(input string) int {
	runes := []rune(strings.TrimSpace(input))
	slices.SortFunc(runes, func(a, b rune) int {
		indexA := strings.IndexRune(sort_order, a)
		indexB := strings.IndexRune(sort_order, b)
		return cmp.Compare(indexA, indexB)
	})
	
	return part1(string(runes))
}
