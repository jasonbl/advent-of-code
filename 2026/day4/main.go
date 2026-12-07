package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var data string

func main() {
	barcodes := strings.Fields(data)
	fmt.Printf("Part 1: %d\n", partOne(barcodes))
	fmt.Printf("Part 2: %d\n", partTwo(barcodes))
}

func partOne(barcodes []string) int {
	total := 0
	for _, barcode := range barcodes {
		total += minInstructions(barcode)
	}

	return total
}

func partTwo(barcodes []string) int {
	return minInstructions(strings.Join(barcodes, ""))
}

func minInstructions(barcode string) int {
	for i := 1; i <= len(barcode); i++ {
		if isValidSize(barcode, i) {
			return i
		}
	}

	return -1
}

func isValidSize(barcode string, size int) bool {
	instructions := []rune(strings.Repeat("?", size))
	for i, c := range barcode {
		if c == '?' {
			continue
		}

		j := i % size
		if instructions[j] == '?' {
			instructions[j] = c
		} else if instructions[j] != c {
			return false
		}
	}

	return true
}
