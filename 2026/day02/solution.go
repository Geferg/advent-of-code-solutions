package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
	"slices"
	"cmp"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func waypointColorToPosition(color rune) int {
	switch(string(color)) {
	case "o":
		return 0
	case "y":
		return 1
	case "g":
		return 2
	case "b":
		return 3
	case "v":
		return 4
	case "r":
		return 5
	}

	panic("Unexpected color")
}

func waypointDistance(colorA, colorB rune) int {
	result := 0
	positionA := waypointColorToPosition(colorA)
	positionB := waypointColorToPosition(colorB)

	for {
		//move one step and wrap on edge
		positionA = (positionA + 1) % 6
		result += 1

		if positionA == positionB {
			return result
		}
	}
}

func programDistance(program []string) int {
	result := 0
	for i := range len(program) - 1 {
		colorA, _ := utf8.DecodeRuneInString(program[i])
		colorB, _ := utf8.DecodeRuneInString(program[i + 1])
		distance := waypointDistance(colorA, colorB)

		result += distance
		// fmt.Printf("%s -> %s: %d\n", string(colorA), string(colorB), distance)
	}

	return result
}

func main() {
	// Read input file
	home, e := os.UserHomeDir()
	check(e)

	path := filepath.Join(
		home,
		"projects",
		"advent-of-code-solutions",
		"2026",
		"day02",
		"input.txt",
	)

	inputRaw, e := os.ReadFile(path)
	check(e)

	// Get program distance
	inputClean := strings.TrimSuffix(string(inputRaw), "\n")
	input := strings.Split(inputClean, "")

	//start at red waypoint
	input = slices.Insert(input, 0, "r")

	fmt.Printf("Total distance: %d\n", programDistance(input))

	// Rearange program for maximum distance
	distanceCmp := func(a, b string) int {
		colorA, _ := utf8.DecodeRuneInString(a)
		colorB, _ := utf8.DecodeRuneInString(b)
		positionA := waypointColorToPosition(colorA)
		positionB := waypointColorToPosition(colorB)
		return cmp.Compare(positionB, positionA)
	}

	slices.SortFunc(input, distanceCmp)
	fmt.Printf("Total maximized distance: %d\n", programDistance(input))

}
