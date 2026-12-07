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

type Point struct {
	X int
	Y int
}

func newPoint(x, y int) Point {
	return Point{
		X: x,
		Y: y,
	}
}

// Assumes these are the top two corners
func isAlignedSquare(left, right Point, grid []string) bool {
	// Check for valid corners
	if grid[left.Y][left.X] != '#' || grid[right.Y][right.X] != '#' {
		return false
	}
	offset := right.X - left.X
	return offset != 0 && left.Y+offset < len(grid) && grid[left.Y+offset][left.X] == '#' && grid[left.Y+offset][right.X] == '#'
}

func countAlignedPairs(left Point, grid []string) int {
	total := 0
	for x := left.X; x < len(grid[left.Y]); x++ {
		if isAlignedSquare(left, newPoint(x, left.Y), grid) {
			total++
		}
	}
	return total
}

func countAlignedSquares(input []string) int {
	total := 0
	for y, yStr := range input {
		for x, xRune := range yStr {
			if xRune == '#' {
				total += countAlignedPairs(newPoint(x, y), input)
			}
		}
	}
	return total
}

func part1(input string) int {

	return countAlignedSquares(slices.Collect(strings.Lines(input)))
}

func inBounds(point Point, grid []string) bool {
	return point.X >= 0 && point.Y >= 0 && point.Y < len(grid) && point.X < len(grid[point.Y])
}

func isSquare(left, right Point, grid []string) bool {
	// Check for valid corners
	if grid[left.Y][left.X] != '#' || grid[right.Y][right.X] != '#' {
		return false
	}
	// How far apart on the X axis are left and right
	deltaX := right.X - left.X
	// How far apart on the Y axis are left and right (could only be zero or negative)
	deltaY := left.Y - right.Y
	bottomLeft := newPoint(left.X+deltaY, left.Y+deltaX)
	bottomRight := newPoint(right.X+deltaY, right.Y+deltaX)
	return inBounds(bottomLeft, grid) && inBounds(bottomRight, grid) && grid[bottomLeft.Y][bottomLeft.X] == '#' && grid[bottomRight.Y][bottomRight.X] == '#'
}

func countSquares(input []string) int {
	total := 0
	for y, yStr := range input {
		for x, xRune := range yStr {
			if xRune == '#' {
				total += countPairs(newPoint(x, y), input)
			}
		}
	}
	return total
}

func countPairs(left Point, grid []string) int {
	total := 0
	for y := left.Y; y < len(grid); y++ {
		for x := left.X + 1; x < len(grid[y]); x++ {
			if isSquare(left, newPoint(x, y), grid) {
				total++
			}
		}
	}
	return total
}

func part2(input string) int {
	return countSquares(slices.Collect(strings.Lines(input)))
}
