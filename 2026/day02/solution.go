package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
	"slices"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func waypointColorToPosition(color rune) int {
	switch(string(color)) {
	case "r":
		return 0
	case "o":
		return 1
	case "y":
		return 2
	case "g":
		return 3
	case "b":
		return 4
	case "v":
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

	// Get robot program
	inputClean := strings.TrimSuffix(string(inputRaw), "\n")
	input := strings.Split(inputClean, "")

	//start at red waypoint
	input = slices.Insert(input, 0, "r")

	cumulativeDistance := 0
	for i := range len(input) - 1 {
		colorA, _ := utf8.DecodeRuneInString(input[i])
		colorB, _ := utf8.DecodeRuneInString(input[i + 1])
		distance := waypointDistance(colorA, colorB)

		cumulativeDistance += distance

		fmt.Printf("%s -> %s: %d\n", string(colorA), string(colorB), distance)
	}

	fmt.Printf("Total distance: %d\n", cumulativeDistance)
}
