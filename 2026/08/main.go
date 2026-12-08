package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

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

	var seed string
	var start, length int
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		switch strings.ToLower(strings.TrimSpace(k)) {
		case "seed":
			seed = v
		case "password start":
			start, _ = strconv.Atoi(v)
		case "password length":
			length, _ = strconv.Atoi(v)
		}
	}

	// Password start is 1-based.
	need := start - 1 + length
	s := []byte(seed)
	for n := 1; len(s) < need; n++ {
		if 2*n-1 > len(s) {
			fmt.Fprintln(os.Stderr, "string too short to continue at step", n)
			os.Exit(1)
		}
		// N letters starting at the Nth letter (index n-1), appended reversed.
		chunk := s[n-1 : 2*n-1]
		rev := make([]byte, n)
		for i := 0; i < n; i++ {
			rev[i] = chunk[n-1-i]
		}
		s = append(s, rev...)
	}
	fmt.Println(string(s[start-1 : start-1+length]))
}
