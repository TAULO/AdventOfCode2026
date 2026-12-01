package main

import (
	"AdventOfCode2026/internal/aoc"
	"fmt"
	"slices"
	"sort"
	"strconv"
)

func main() {
	lines, err := aoc.ReadLines("input.txt")
	if err != nil {
		panic(err)
	}
	slices.Sort(lines)

	var v [][]string

	for i := 0; i < len(lines); {
		line := lines[i]
		var slice []string

		for line == lines[i] {
			slice = append(slice, line)
			i++

			if i == len(lines) {
				break
			}
		}

		v = append(v, slice)
	}

	sort.Slice(v, func(i, j int) bool {
		return len(v[i]) < len(v[j])
	})

	res := 1
	for _, slice := range v[:3] {
		i, err := strconv.Atoi(slice[0])

		if err != nil {
			panic(err)
		}

		res *= i
	}

	fmt.Println(res)
}

// psudo code
// 1. turn into sorted array
// 2. insert same string new array of arrays
// 3. get top three largest arrays in array
