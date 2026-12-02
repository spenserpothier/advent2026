package main

// https://adventofcode.com/2026/day/1

import (
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
)

const testInput = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

func main() {

	var input string

	if len(os.Args) > 1 {
		b, err := os.ReadFile("day01/input.txt")
		if err != nil {
			log.Panicf("failed to read input: %v", err)
		}
		input = string(b)
	} else {
		input = testInput
	}

	counter := make(map[int]int)
	for _, v := range strings.Split(input, "\n") {
		val, err := strconv.Atoi(v)
		if err != nil {
			panic(err)
		}
		counter[val]++
	}

	keys := make([]int, 0, len(counter))

	for key := range counter {
		keys = append(keys, key)
	}

	sort.SliceStable(keys, func(i, j int) bool {
		return counter[keys[i]] > counter[keys[j]]
	})

	top := keys[:3]
	bottom := keys[len(keys)-3:]
	solutionTop := top[0] * top[1] * top[2]
	solutionBottom := bottom[0] * bottom[1] * bottom[2]

	fmt.Println(solutionTop)
	fmt.Println(solutionBottom)
}
