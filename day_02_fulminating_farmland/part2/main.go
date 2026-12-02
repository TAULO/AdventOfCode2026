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

	waypoint := lines[0]
	//program := "rybryb"
	program := "yyyrggroovgrgoryryvrvoogryyyvygrvrrgyrvyrgroggroggyvgryvvgyvogrgorgoroogggryrovryyooroyrvrvoyyoyvygvrryoyvorygggrryorogoyvogrrggyvoyovvrgogyyogrgrrrrogvrrrrrgyyoryrrygvggrrrroyrgrygororvggoygrvrgrryyryvyggrgrrrgrgorrvrggorryroogyyygyoyryvrgrgrrryrryryyogogovogoggrrryvrovroyyyrrvrrryyrrrvgggroogyyyrogvgyrogrggoygrovyvrygyrvoyroogvgorvvrorggvrvvvgrggggroyvogygvgoggvrogogyooyorrgyygyoooggrgryoygrgvrrrrryrryroogryovyovryrorooyrorygyvorgovyryvrgryrygryrrygoygorororrryvoovrryoryggrgrvyyrrrgvrrororgvgrgrroryoyygryrorrgooogyyoogoroygygyyyrgoyyogrrrvoyorrogogrggoygrrrvgoyvoyrggryrovvgoorgryorvgrgvroogorggrrovyrryyvrrryvrgggggorryyrggrgrorogrggogygvyrrrggoyryogoyygovrrvgyrvvrrrgryggyyrgrrrggrrgrvrvyrvyrrvrgygrrygrooyvyoovvyyrorrggogrgrorrvyrrroyoggyorrygoogorvgorrvgyvoggroyogrrovgrgoogrrovvogovvyryvyggyoygoyyvvvyvryvoyyyryyrrgrgryvoorrvyrvrggryogygrroygogyvrrrrooyoyrroryyoroorgvgogrrygyorovvoygoggrgoyygyyoorvryyvrgrggvorrgryoooyoygryyovrgoryyyvryrygyyroygoyovvrrgrygyygogrroo"

	fmt.Println(calculateLongestDistance(waypoint, program))
}

func calculateLongestDistance(waypoint string, program string) int {
	remaining := make(map[string]int)

	for i := 0; i < len(program); i++ {
		remaining[string(program[i])]++
	}

	fmt.Println(program, remaining)

	position := 0
	totalDistance := 0

	for len(remaining) > 0 {
		longestDistance := -1
		bestChar := ""

		for char, count := range remaining {
			if count == 0 {
				continue
			}

			distance := 0

			for step := 1; step <= len(waypoint); step++ {
				nextPosition := (position + step) % len(waypoint)

				if string(waypoint[nextPosition]) == char {
					distance = step
					break
				}
			}

			if distance > longestDistance {
				longestDistance = distance
				bestChar = char
			}
		}

		totalDistance += longestDistance
		remaining[bestChar]--
		position = (position + longestDistance) % len(waypoint)

		if remaining[bestChar] == 0 {
			delete(remaining, bestChar)
		}
	}

	return totalDistance
}
