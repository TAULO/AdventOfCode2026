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

	var newLines = strings.Join(lines, "")
	fmt.Println(shortestInstructions(newLines))
}

func shortestInstructions(line string) int {
	for instructionLen := 1; instructionLen <= len(line); instructionLen++ {
		slots := make([]rune, instructionLen)
		valid := true

		for barcodePos, barcode := range line {
			if barcode == '?' {
				continue
			}

			instructionPosition := barcodePos % instructionLen

			if slots[instructionPosition] == 0 {
				slots[instructionPosition] = barcode
			} else if slots[instructionPosition] != barcode {
				valid = false
				break
			}
		}

		if valid {
			return instructionLen
		}
	}

	return len(line)
}
