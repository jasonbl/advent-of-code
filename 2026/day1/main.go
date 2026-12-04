package main

import (
	"cmp"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	data, err := os.ReadFile("2026/day1/input.txt")
	if err != nil {
		log.Fatal(err)
	}

	input := strings.Fields(string(data))
	counts := make(map[int]int, len(input))
	for _, s := range input {
		num, err := strconv.Atoi(s)
		if err != nil {
			log.Fatal(err)
		}

		counts[num]++
	}

	sorted := slices.SortedFunc(maps.Keys(counts), func(one, two int) int {
		return cmp.Compare(counts[two], counts[one])
	})

	fmt.Printf("Part 1: %d\n", sorted[0]*sorted[1]*sorted[2])
	fmt.Printf("Part 2: %d\n", sorted[len(sorted)-1]*sorted[len(sorted)-2]*sorted[len(sorted)-3])
}
