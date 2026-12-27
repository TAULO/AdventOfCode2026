package main

import (
	"fmt"
	"strings"

	"AdventOfCode2026/internal/aoc"
)

func main() {
	lines, err := aoc.ReadLines("input.txt")
	if err != nil {
		panic(err)
	}

	m := make(map[string]int)

	for _, l1 := range lines {
		split := strings.Split(l1, "-")
		id := split[0]

		nums := strings.Split(split[1], ",")
		idCount := idNumsCount(id, lines)

		m[id] = len(nums) + idCount
	}

	key := findMaxKey(m)
	fmt.Println(key)
}

func idNumsCount(id string, lines []string) int {
	total := 0
	for _, l := range lines {
		split := strings.Split(l, "-")
		nums := strings.SplitSeq(split[1], ",")
		for num := range nums {
			if strings.TrimSpace(num) == strings.TrimSpace(id) {
				total++
			}
		}
	}

	return total
}

func findMaxKey(m map[string]int) string {
	maxVal := 0
	maxKey := ""
	for k, v := range m {
		if v > maxVal {
			maxKey = k
			maxVal = v
		}
	}

	return maxKey
}
