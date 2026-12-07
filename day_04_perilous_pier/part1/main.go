package main

import (
	"AdventOfCode2026/internal/aoc"
	"fmt"
)

func main() {
	lines, err := aoc.ReadLines("input.txt")
	if err != nil {
		panic(err)
	}

	total := totalRequiredInstructions(lines)
	fmt.Println(total)
}

func totalRequiredInstructions(lines []string) int {
	total := 0

	for _, line := range lines {
		total += shortestInstructions(line)
	}

	return total
}

func shortestInstructions(line string) int {
	for instructionLen := 1; instructionLen <= len(line); instructionLen++ {
		slots := make([]rune, instructionLen)
		valid := true

		fmt.Println(slots)

		for barcodePos, barcode := range line {
			if barcode == '?' {
				continue
			}

			instructionPosition := barcodePos % instructionLen

			if slots[instructionPosition] == 0 {
				slots[instructionPosition] = barcode
			} else if slots[instructionPosition] != barcode {
				valid = false
			}
		}

		if valid {
			return instructionLen
		}
	}

	return len(line)
}

// Edge Cases
// 1. if none are illegible; return 1
// 2. if all are legible; return the shortest pattern

// o??v???y

// insLen=1
// oooooooo

// insLen=2
// o?o?o?o?

// insLen=3
// o??o??o?

// insLen=4
// o??vo??v

// insLen=5
// o??v?o??v?
