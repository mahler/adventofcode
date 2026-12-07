package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// minPeriod returns the smallest p such that the barcode can be produced by
// repeating some p-long instruction list: every residue class mod p may
// contain at most one distinct known color ('?' matches anything).
func minPeriod(code string) int {
	n := len(code)
	for p := 1; p < n; p++ {
		slots := make([]byte, p) // 0 = unconstrained
		ok := true
		for i := 0; i < n && ok; i++ {
			c := code[i]
			if c == '?' {
				continue
			}
			if s := &slots[i%p]; *s == 0 {
				*s = c
			} else if *s != c {
				ok = false
			}
		}
		if ok {
			return p
		}
	}
	if n == 0 {
		return 0
	}
	return n
}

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

	total := 0
	var giant strings.Builder
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		total += minPeriod(line)
		giant.WriteString(line)
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	fmt.Println("Part 1 (per-line total):", total)
	fmt.Println("Part 2 (single barcode):", minPeriod(giant.String()))
}
