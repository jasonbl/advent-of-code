package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	data, err := os.ReadFile("2026/day3/input.txt")
	if err != nil {
		log.Fatal(err)
	}

	lines := strings.Split(string(data), "\n")
	grid := make([][]byte, len(lines))
	for i, line := range lines {
		grid[i] = []byte(line)
	}

	fmt.Printf("Part 1: %d\n", partOne(grid))
	fmt.Printf("Part 2: %d\n", partTwo(grid))
}

func partOne(grid [][]byte) int {
	total := 0
	for y, row := range grid {
		for x, c := range row {
			if c != '#' {
				continue
			}

			for size := 1; x+size < len(row) && y+size < len(grid); size++ {
				if row[x+size] == '#' && grid[y+size][x] == '#' && grid[y+size][x+size] == '#' {
					total++
				}
			}

		}
	}

	return total
}

func partTwo(grid [][]byte) int {
	total := 0
	for y, line := range grid {
		for x, c := range line {
			if c != '#' {
				continue
			}

			for edgeLength := 1; edgeLength < len(grid); edgeLength++ {
				for turnAfter := 1; turnAfter <= edgeLength; turnAfter++ {
					if isSquare(grid, x, y, turnAfter, edgeLength) {
						total++
					}
				}
			}
		}
	}

	return total
}

var directions = [][2]int{{1, 0}, {0, -1}, {-1, 0}, {0, 1}}

const turns = 3

func isSquare(grid [][]byte, x, y, turnAfter, edgeLength int) bool {
	remaining := edgeLength - turnAfter
	for d := range turns {
		x += turnAfter*directions[d][0] + remaining*directions[d+1][0]
		y += turnAfter*directions[d][1] + remaining*directions[d+1][1]
		if !isValid(grid, x, y) || grid[y][x] != '#' {
			return false
		}
	}

	return true
}

func isValid(grid [][]byte, x, y int) bool {
	return x >= 0 && x < len(grid[0]) && y >= 0 && y < len(grid)
}
