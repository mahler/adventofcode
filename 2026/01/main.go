package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type entry struct{ id, count int }

func readCounts(path string) (map[int]int, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	counts := make(map[int]int)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		id, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("invalid ID %q", line)
		}
		counts[id]++
	}
	return counts, scanner.Err()
}

// solve sorts entries by count (descending if mostCommon, else ascending),
// takes the first three, and returns their product.
func solve(entries []entry, mostCommon bool) int {
	sorted := make([]entry, len(entries))
	copy(sorted, entries)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].count != sorted[j].count {
			if mostCommon {
				return sorted[i].count > sorted[j].count
			}
			return sorted[i].count < sorted[j].count
		}
		return sorted[i].id < sorted[j].id
	})

	if len(sorted) > 3 && sorted[2].count == sorted[3].count {
		fmt.Fprintln(os.Stderr, "warning: tie for third place")
	}

	product := 1
	for _, e := range sorted[:3] {
		fmt.Printf("  ID %d appears %d times\n", e.id, e.count)
		product *= e.id
	}
	return product
}

func main() {
	path := "input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	counts, err := readCounts(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	if len(counts) < 3 {
		fmt.Fprintln(os.Stderr, "fewer than three distinct IDs")
		os.Exit(1)
	}

	entries := make([]entry, 0, len(counts))
	for id, c := range counts {
		entries = append(entries, entry{id, c})
	}

	fmt.Println("Part 1 (three most common):")
	fmt.Println("  Product:", solve(entries, true))
	fmt.Println("Part 2 (three least common):")
	fmt.Println("  Product:", solve(entries, false))
}
