package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	data, _ := os.ReadFile("input.txt")
	fmt.Println("Part 1:")
	fmt.Println(part1(string(data)))
	fmt.Println("Part 2:")
	fmt.Println(part2(string(data)))

}

func getOrderedFrequencies(input string) []int {
	collection := make(map[int]int)
	for s := range strings.Lines(input) {
		num, _ := strconv.Atoi(strings.TrimSpace(s))
		collection[num]++
	}
	return slices.SortedFunc(maps.Keys(collection), func(a, b int) int {
		return cmp.Compare(collection[b], collection[a])
	})
}

func part1(input string) int {
	vals := getOrderedFrequencies(input)

	return vals[0] * vals[1] * vals[2]
}

func part2(input string) int {
	vals := getOrderedFrequencies(input)

	return vals[len(vals)-1] * vals[len(vals)-2] * vals[len(vals)-3]
}
