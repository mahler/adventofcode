package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	path := "input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	f, err := os.Open(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error opening file:", err)
		os.Exit(1)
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
			fmt.Fprintln(os.Stderr, "invalid ID:", line)
			os.Exit(1)
		}
		counts[id]++
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "error reading file:", err)
		os.Exit(1)
	}

	type entry struct{ id, count int }
	entries := make([]entry, 0, len(counts))
	for id, c := range counts {
		entries = append(entries, entry{id, c})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].count != entries[j].count {
			return entries[i].count > entries[j].count
		}
		return entries[i].id < entries[j].id
	})

	if len(entries) < 3 {
		fmt.Fprintln(os.Stderr, "fewer than three distinct IDs")
		os.Exit(1)
	}

	// Warn if the third place is tied with the fourth (ambiguous)
	if len(entries) > 3 && entries[2].count == entries[3].count {
		fmt.Fprintln(os.Stderr, "warning: tie for third place")
	}

	product := 1
	for _, e := range entries[:3] {
		fmt.Printf("ID %d appears %d times\n", e.id, e.count)
		product *= e.id
	}
	fmt.Println("Product:", product)
}
