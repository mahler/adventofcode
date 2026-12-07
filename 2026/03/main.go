package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	path := "input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	f, err := os.Open(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	defer f.Close()

	var grid [][]bool
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1024*1024), 16*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		row := make([]bool, len(line))
		for i, c := range line {
			switch c {
			case '#':
				row[i] = true
			case '.':
			default:
				fmt.Fprintf(os.Stderr, "invalid character %q\n", c)
				os.Exit(1)
			}
		}
		grid = append(grid, row)
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	fmt.Println("Part 1 (grid-aligned):", countAligned(grid))
	fmt.Println("Part 2 (any rotation):", countAny(grid))
}

func tree(grid [][]bool, r, c int) bool {
	return r >= 0 && r < len(grid) && c >= 0 && c < len(grid[r]) && grid[r][c]
}

// countAligned counts grid-aligned squares whose four corners are all trees.
func countAligned(grid [][]bool) int {
	count := 0
	for r := range grid {
		for c1 := range grid[r] {
			if !grid[r][c1] {
				continue
			}
			for c2 := c1 + 1; c2 < len(grid[r]); c2++ {
				if !grid[r][c2] {
					continue
				}
				k := c2 - c1
				if tree(grid, r+k, c1) && tree(grid, r+k, c2) {
					count++
				}
			}
		}
	}
	return count
}

// countAny counts squares at any rotation. Every square has four edge
// vectors that are 90-degree rotations of each other, and exactly one of them
// satisfies a > 0 && b >= 0. Walking the square in a fixed direction, each
// corner starts exactly one such edge, so enumerating every tree p and every
// edge vector (a, b) with a > 0, b >= 0 counts each square exactly once.
func countAny(grid [][]bool) int {
	h := len(grid)
	w := 0
	for _, row := range grid {
		if len(row) > w {
			w = len(row)
		}
	}

	count := 0
	for r := range grid {
		for c := range grid[r] {
			if !grid[r][c] {
				continue
			}
			for a := 1; a < w+h; a++ {
				for b := 0; b < w+h; b++ {
					// Corners: p, p+(a,b), p+(a-b, b+a), p+(-b, a)
					// (a is the column step, b the row step)
					r1, c1 := r+b, c+a
					r2, c2 := r+b+a, c+a-b
					r3, c3 := r+a, c-b
					if r2 >= h || r3 >= h || r1 >= h {
						break
					}
					if c1 >= w {
						break
					}
					if tree(grid, r1, c1) && tree(grid, r2, c2) && tree(grid, r3, c3) {
						count++
					}
				}
			}
		}
	}
	return count
}
