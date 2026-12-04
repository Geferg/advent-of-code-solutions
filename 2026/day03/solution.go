package main

import (
	"strings"
	"os"
	"fmt"
	"path/filepath"
	"strconv"
)

const TREE string = "#"
const GROUND string = "."

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func getInputString(day int, filename string) string {
	home, e := os.UserHomeDir()
	check(e)

	leadingZero := ""

	if day < 10 {
		leadingZero = "0"
	}

	dayDir := strings.Join([]string{"day", leadingZero, strconv.Itoa(day)}, "")

	path := filepath.Join(
		home,
		"projects",
		"advent-of-code-solutions",
		"2026",
		dayDir,
		filename,
	)

	inputRaw, e := os.ReadFile(path)
	check(e)

	inputClean := strings.TrimSuffix(string(inputRaw), "\n")

	return inputClean
}

func createForest(forestInput string) [][]string {
	lines := strings.Split(forestInput, "\n")
	forestLength := len(lines)
	result := make([][]string, forestLength)

	for i := range forestLength {
		points := strings.Split(lines[i], "")
		result[i] = points
	}

	return result
}

func main() {
	input := getInputString(3, "input.txt")
	forest := createForest(input)
	result := 0

	for y, row := range forest {
		for x, _ := range row {
			offset := 0
			for {
				offset++

				if x + offset >= len(forest) || y + offset >= len(forest) {
					break
				}

				pointA := forest[y][x]
				pointB := forest[y][x + offset]
				pointC := forest[y + offset][x]
				pointD := forest[y + offset][x + offset]

				if pointA == TREE && pointB == TREE && pointC == TREE && pointD == TREE {
					result++
					fmt.Printf("(%d, %d) +%d\n", x, y, offset)
				}
			}
		}
	}

	fmt.Println(result)
}
