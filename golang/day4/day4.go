package main

import (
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

func slicesMatch(barcodes [][]rune) bool {
	if len(barcodes) == 0 {
		return false
	}
	current_strictest := []rune(barcodes[0])
	for _, s := range barcodes {
		for i, r := range s {
			if current_strictest[i] == '?' {
				current_strictest[i] = r
			}
			if r != '?' && current_strictest[i] != r {
				return false
			}
		}
	}
	return true
}

func minimumSlice(barcode string) int {
	for n := range len(barcode) {
		chunks := slices.Chunk([]rune(barcode), n+1)
		if slicesMatch(slices.Collect(chunks)) {
			return n + 1
		}
	}
	return len(barcode)
}

func part1(input string) int {
	total := 0
	for n := range strings.Lines(input) {
		total += minimumSlice(strings.TrimSpace(n))
	}
	return total
}

func part2(input string) int {
	trimmed := strings.ReplaceAll(input, "\n", "")
	return minimumSlice(trimmed)
}
