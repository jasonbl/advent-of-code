package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

const (
	pattern  = "roygbv"
	priority = "rvbgyo"
)

func main() {
	data, err := os.ReadFile("2026/day2/input.txt")
	if err != nil {
		log.Fatal(err)
	}

	input := string(data)
	fmt.Printf("Part 1: %d\n", partOne(input))
	fmt.Printf("Part 2: %d\n", partTwo(input))
}

func partOne(instructions string) int {
	total, curr := 0, 0
	for _, c := range instructions {
		next := strings.IndexRune(pattern, c)
		total += distance(curr, next)
		curr = next
	}

	return total
}

func partTwo(instructions string) int {
	counts := make([]int, len(pattern))
	for _, c := range instructions {
		counts[strings.IndexRune(pattern, c)]++
	}

	total, curr := 0, 0
	for i, c := range priority {
		if counts[i] > 0 {
			next := strings.IndexRune(pattern, c)
			total += distance(curr, next) + len(pattern)*(counts[i]-1)
			curr = next
		}
	}

	return total
}

func distance(curr, next int) int {
	n := len(pattern)
	dist := (n + next - curr) % n
	if dist == 0 {
		dist = n
	}
	return dist
}
