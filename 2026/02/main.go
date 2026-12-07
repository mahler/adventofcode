package main

import (
	"fmt"
	"os"
	"strings"
)

const pattern = "roygbv"

// dist returns the distance from pattern index pos to the next waypoint
// of pattern index target (1..6, never 0).
func dist(pos, target int) int {
	d := (target - pos + len(pattern)) % len(pattern)
	if d == 0 {
		d = len(pattern)
	}
	return d
}

func part1(program string) int {
	pos, total := 0, 0
	for _, c := range program {
		target := strings.IndexRune(pattern, c)
		total += dist(pos, target)
		pos = target
	}
	return total
}

// part2 rearranges the program greedily: at every step use the remaining
// instruction that yields the largest distance. Each color gives a distinct
// distance from any position, so the choice is never ambiguous.
func part2(program string) int {
	var counts [6]int
	for _, c := range program {
		counts[strings.IndexRune(pattern, c)]++
	}

	pos, total := 0, 0
	for remaining := len(program); remaining > 0; remaining-- {
		best, bestDist := -1, 0
		for t := 0; t < len(pattern); t++ {
			if counts[t] == 0 {
				continue
			}
			if d := dist(pos, t); d > bestDist {
				best, bestDist = t, d
			}
		}
		counts[best]--
		total += bestDist
		pos = best
	}
	return total
}

func main() {
	path := "input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	program := strings.TrimSpace(string(data))

	for _, c := range program {
		if !strings.ContainsRune(pattern, c) {
			fmt.Fprintf(os.Stderr, "invalid color %q\n", c)
			os.Exit(1)
		}
	}

	fmt.Println("Part 1:", part1(program))
	fmt.Println("Part 2:", part2(program))
}
