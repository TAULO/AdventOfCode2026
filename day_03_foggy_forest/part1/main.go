package main

import (
	"AdventOfCode2026/internal/aoc"
	"fmt"
)

func main() {
	lines, err := aoc.ReadLines("test_input.txt")
	if err != nil {
		panic(err)
	}

	const Tree = '#'
	res := 0

	x, y := getGridDimension(lines)

	for row := range y {
		for column := range x {
			for size := 1; size < min(y-row, x-column); size++ {
				endRow := row + size
				endCol := column + size

				topLeft := lines[row][column]
				topRight := lines[row][endCol]
				bottomLeft := lines[endRow][column]
				bottomRight := lines[endRow][endCol]

				if topLeft == Tree && topRight == Tree && bottomLeft == Tree && bottomRight == Tree {
					res++
				}
			}
		}
	}

	fmt.Println(res)
}

func getGridDimension(lines []string) (int, int) {
	return len(lines[0]), len(lines)
}

//r := lines[j][pos]
//rd := lines[pos][pos]
//d := lines[pos][i]

// 4x4
// #..# .##. .##. #..#

// 1. find the grid dimensions x/y
// 2. check if the current index is a tree
// 3. if the current index is a tree, check if there is a tree; right, right-down and down
// 4. if all dimensions are trees, then it is a square
// 5. if no square is found, then go down to the next dimension (3x3, 2x2, 1x1)
// 6. if no square is found on either dimension, then go to the next index
