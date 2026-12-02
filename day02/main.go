package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

const (
	testInput = `obbvb`
	pattern   = `roygbv`
)

func main() {
	var input string

	if len(os.Args) > 1 {
		b, err := os.ReadFile("day02/input.txt")
		if err != nil {
			log.Panicf("failed to read input: %v", err)
		}
		input = string(b)
	} else {
		input = testInput
	}
	fmt.Println(traverse(rearrange(input)))
}

func traverse(program string) int {
	totalDistance := 0
	lastWaypoint := "r"
	totalString := fmt.Sprint(strings.Repeat(pattern, len(program)+1))
	for _, v := range program {
		pos := strings.Index(totalString, string(v))
		if string(v) == lastWaypoint {
			totalDistance += len(pattern)
		} else {
			totalDistance += pos
		}
		lastWaypoint = string(v)
		totalString = totalString[pos:]
	}
	return totalDistance
}

func rearrange(program string) string {
	counter := make(map[string]int)
	for _, v := range program {
		counter[string(v)]++
	}
	return fmt.Sprint(
		strings.Repeat("r", counter["r"]),
		strings.Repeat("v", counter["v"]),
		strings.Repeat("b", counter["b"]),
		strings.Repeat("g", counter["g"]),
		strings.Repeat("y", counter["y"]),
		strings.Repeat("o", counter["o"]),
	)
}
