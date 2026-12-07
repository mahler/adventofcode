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

	fmt.Println("Squares:", countSquares(grid))
}

// countSquares counts grid-aligned squares whose four corners are all trees.
// For every pair of trees in the same row (the top edge of a square), the side
// length is the column difference; we then check the two bottom corners.
func countSquares(grid [][]bool) int {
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
				r2 := r + (c2 - c1)
				if r2 >= len(grid) {
					break // sides only get longer
				}
				if c1 < len(grid[r2]) && c2 < len(grid[r2]) && grid[r2][c1] && grid[r2][c2] {
					count++
				}
			}
		}
	}
	return count
}
