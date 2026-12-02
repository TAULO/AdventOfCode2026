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

	waypoint := strings.Split(lines[0], "")
	program := "yyyrggroovgrgoryryvrvoogryyyvygrvrrgyrvyrgroggroggyvgryvvgyvogrgorgoroogggryrovryyooroyrvrvoyyoyvygvrryoyvorygggrryorogoyvogrrggyvoyovvrgogyyogrgrrrrogvrrrrrgyyoryrrygvggrrrroyrgrygororvggoygrvrgrryyryvyggrgrrrgrgorrvrggorryroogyyygyoyryvrgrgrrryrryryyogogovogoggrrryvrovroyyyrrvrrryyrrrvgggroogyyyrogvgyrogrggoygrovyvrygyrvoyroogvgorvvrorggvrvvvgrggggroyvogygvgoggvrogogyooyorrgyygyoooggrgryoygrgvrrrrryrryroogryovyovryrorooyrorygyvorgovyryvrgryrygryrrygoygorororrryvoovrryoryggrgrvyyrrrgvrrororgvgrgrroryoyygryrorrgooogyyoogoroygygyyyrgoyyogrrrvoyorrogogrggoygrrrvgoyvoyrggryrovvgoorgryorvgrgvroogorggrrovyrryyvrrryvrgggggorryyrggrgrorogrggogygvyrrrggoyryogoyygovrrvgyrvvrrrgryggyyrgrrrggrrgrvrvyrvyrrvrgygrrygrooyvyoovvyyrorrggogrgrorrvyrrroyoggyorrygoogorvgorrvgyvoggroyogrrovgrgoogrrovvogovvyryvyggyoygoyyvvvyvryvoyyyryyrrgrgryvoorrvyrvrggryogygrroygogyvrrrrooyoyrroryyoroorgvgogrrygyorovvoygoggrgoyygyyoorvryyvrgrggvorrgryoooyoygryyovrgoryyyvryrygyyroygoyovvrrgrygyygogrroo"

	fmt.Println(countTotalDistance(waypoint, strings.Split(program, "")))
}

func countTotalDistance(waypoint []string, program []string) int {
	programCounter := 0
	distance := 0
	i := 0

	for programCounter < len(program) {
		if i >= len(waypoint) {
			i = 0
		}

		char := waypoint[i]
		nextWaypoint := program[programCounter]

		if char == nextWaypoint {
			programCounter++
		}

		i++
		distance++
	}

	return distance - 1
}

// find starting pos (r)
// count current position until the next position for the program
