package main

import (
	"fmt"
	"os"
	"regexp"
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

type Button struct {
	n     int
	apply func(int) int
}

var (
	numButtonRe       = regexp.MustCompile(`\[(\d)\]`)
	multButtonRe      = regexp.MustCompile(`\[\*(\d)\]`)
	divButtonRe       = regexp.MustCompile(`\[/(\d)\]`)
	replaceButtonRe   = regexp.MustCompile(`\[(\d)->(\d)\]`)
	octButtonRe       = regexp.MustCompile(`\[oct\]`)
	backspaceButtonRe = regexp.MustCompile(`\[bksp\]`)
)

func applyButton(input int, buttonStr string) int {
	if matches := numButtonRe.FindStringSubmatch(buttonStr); matches != nil {
		num, _ := strconv.Atoi(matches[1])
		return input*10 + num
	}

	if matches := multButtonRe.FindStringSubmatch(buttonStr); matches != nil {
		num, _ := strconv.Atoi(matches[1])
		return input * num
	}

	if matches := divButtonRe.FindStringSubmatch(buttonStr); matches != nil {
		num, _ := strconv.Atoi(matches[1])
		return input / num
	}

	if matches := replaceButtonRe.FindStringSubmatch(buttonStr); matches != nil {
		strRep := fmt.Sprintf("%d", input)
		res := strings.ReplaceAll(strRep, matches[1], matches[2])
		p, _ := strconv.Atoi(res)
		return p
	}

	if matches := octButtonRe.FindStringSubmatch(buttonStr); matches != nil {
		strRep := fmt.Sprintf("%o", input)
		res, _ := strconv.Atoi(strRep)
		return res
	}

	if matches := backspaceButtonRe.FindStringSubmatch(buttonStr); matches != nil {
		return input / 10
	}

	panic("Unreachable in theory")
	// return input
}

func permute(current, depth int, buttons []string, visited map[int]bool) {
	for _, b := range buttons {
		res := applyButton(current, b)
		visited[res] = true
		if depth > 1 {
			permute(res, depth-1, buttons, visited)
		}
	}
}

func part1(input string) int {
	visited := make(map[int]bool)
	buttons := strings.Split(strings.TrimSpace(input), " ")
	permute(0, 3, buttons, visited)
	fmt.Println(visited)
	total := 0
	for k, _ := range visited {
		total += k
	}
	return total
}

func permuteAll(current int, buttons []string, visited map[int]bool) {

	visited[current] = true
	for _, b := range buttons {
		res := applyButton(current, b)
		if res > 9999 {
			res = current
		}
		if _, ok := visited[res]; !ok {
			permuteAll(res, buttons, visited)
		}
	}
}

func part2(input string) int {
	visited := make(map[int]bool)
	buttons := strings.Split(strings.TrimSpace(input), " ")
	permuteAll(0, buttons, visited)
	// fmt.Println(visited)
	total := 0
	for k, _ := range visited {
		total += k
	}
	return total
}
