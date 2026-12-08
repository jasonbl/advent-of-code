package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

type operation int

type button struct {
	val1 int
	val2 int
	op   operation
}

const (
	appendOp operation = iota
	multiplyOp
	divideOp
	replaceOp
	octalOp
	deleteOp
)

func main() {
	buttons := parseButtons(strings.Split(input, " "))
	fmt.Printf("Part 1: %d\n", partOne(buttons))
	fmt.Printf("Part 2: %d\n", partTwo(buttons))
}

func partOne(buttons []button) int {
	seen := map[int]bool{}
	collectReachableInPresses(buttons, 0, 3, seen)
	return sumKeys(seen)
}

func partTwo(buttons []button) int {
	seen := map[int]bool{}
	collectReachable(buttons, 0, seen)
	return sumKeys(seen)
}

func sumKeys(m map[int]bool) int {
	sum := 0
	for value := range m {
		sum += value
	}
	return sum
}

func collectReachableInPresses(buttons []button, value, presses int, seen map[int]bool) {
	if presses == 0 {
		return
	}

	for _, b := range buttons {
		next := pressButton(value, b)
		seen[next] = true
		collectReachableInPresses(buttons, next, presses-1, seen)
	}
}

func collectReachable(buttons []button, value int, seen map[int]bool) {
	for _, b := range buttons {
		next := pressButton(value, b)
		if next > 9999 || seen[next] {
			continue
		}

		seen[next] = true
		collectReachable(buttons, next, seen)
	}
}

func parseButtons(buttons []string) []button {
	parsed := make([]button, len(buttons))
	for i, b := range buttons {
		stripped := b[1 : len(b)-1]
		switch {
		case stripped[0] == '*':
			parsed[i] = button{val1: mustAtoi(stripped[1:]), op: multiplyOp}
		case stripped[0] == '/':
			parsed[i] = button{val1: mustAtoi(stripped[1:]), op: divideOp}
		case strings.Contains(stripped, "->"):
			split := strings.Split(stripped, "->")
			parsed[i] = button{val1: mustAtoi(split[0]), val2: mustAtoi(split[1]), op: replaceOp}
		case stripped == "oct":
			parsed[i] = button{op: octalOp}
		case stripped == "bksp":
			parsed[i] = button{op: deleteOp}
		default:
			parsed[i] = button{val1: mustAtoi(stripped), op: appendOp}
		}
	}
	return parsed
}

func pressButton(value int, b button) int {
	switch b.op {
	case appendOp:
		return 10*value + b.val1
	case multiplyOp:
		return value * b.val1
	case divideOp:
		return value / b.val1
	case replaceOp:
		return mustAtoi(strings.ReplaceAll(strconv.Itoa(value), strconv.Itoa(b.val1), strconv.Itoa(b.val2)))
	case octalOp:
		return mustAtoi(strconv.FormatInt(int64(value), 8))
	case deleteOp:
		return value / 10
	default:
		panic(fmt.Sprintf("invalid operation %d", b.op))
	}
}

func mustAtoi(s string) int {
	value, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return value
}
