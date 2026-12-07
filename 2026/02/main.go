package main

import (
	"fmt"
	"os"
	"strings"
)

const pattern = "roygbv"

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

	pos := 0 // robot starts on the red waypoint (index 0 of the pattern)
	total := 0
	for _, c := range program {
		target := strings.IndexRune(pattern, c)
		if target < 0 {
			fmt.Fprintf(os.Stderr, "invalid color %q\n", c)
			os.Exit(1)
		}
		// Distance to the *next* waypoint of that color: 1..6 (never 0)
		dist := (target - pos + len(pattern)) % len(pattern)
		if dist == 0 {
			dist = len(pattern)
		}
		total += dist
		pos = target
	}

	fmt.Println("Total distance:", total)
}
