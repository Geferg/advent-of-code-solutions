package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"maps"
	"slices"
	"cmp"
	"strconv"
)


func check(e error) {
	if e != nil {
		panic(e)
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
		"day01",
		"input.txt",
	)

	inputRaw, e := os.ReadFile(path)
	check(e)

	// Find frequencies
	inputClean := strings.TrimSuffix(string(inputRaw), "\n")
	input := strings.Split(inputClean, "\n")

	frequencies := make(map[string]int)
	for i := range len(input) - 1 {
		frequencies[input[i]] += 1
	}

	// Order ids by frequency
	idsByFrequency := slices.Collect(maps.Keys(frequencies))
	slices.SortFunc(idsByFrequency, func(a, b string) int {
		return cmp.Compare(frequencies[b], frequencies[a])
	})

	// Get top 3 frequent and accumulate product
	mostFrequentProduct := 1
	for i := range 3 {
		id, _ := strconv.ParseInt(idsByFrequency[i], 0, 64)
		mostFrequentProduct *= int(id)
	}

	// Get bottom 3 frequent and accumulate product
	leastFrequentProduct := 1
	for i := range 3 {
		id, _ := strconv.ParseInt(
			idsByFrequency[len(idsByFrequency) - 1 - i],
			0,
			64,
		)
		leastFrequentProduct *= int(id)
	}

	// Print results
	fmt.Printf(" most frequent ids multiplied: %d\n", mostFrequentProduct)
	fmt.Printf("least frequent ids multiplied: %d\n", leastFrequentProduct)
}
