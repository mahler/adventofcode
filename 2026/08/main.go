package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

var seed string

// charAt returns the letter at 0-based position p of the infinitely
// extended string, without building it.
//
// After step N the string has length L(N) = len(seed) + N(N+1)/2.
// Step N appended the N letters at positions L(N-1) .. L(N)-1, which are
// the reverse of positions N-1 .. 2N-2 (an earlier part of the string).
func charAt(p int64) byte {
	l0 := int64(len(seed))
	for p >= l0 {
		// Smallest N with L(N) > p.
		d := p - l0 + 1 // need N(N+1)/2 >= d
		n := int64(math.Sqrt(2 * float64(d)))
		if n < 1 {
			n = 1
		}
		for n > 1 && l0+(n-1)*n/2 > p {
			n--
		}
		for l0+n*(n+1)/2 <= p {
			n++
		}
		k := p - (l0 + (n-1)*n/2) // offset inside step N's appended block
		p = 2*n - 2 - k           // source position in the earlier string
	}
	return seed[p]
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

	var start, length int64
	for _, line := range strings.Split(string(data), "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), ":")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		switch strings.ToLower(strings.TrimSpace(k)) {
		case "seed":
			seed = v
		case "password start":
			start, _ = strconv.ParseInt(v, 10, 64)
		case "password length":
			length, _ = strconv.ParseInt(v, 10, 64)
		}
	}

	// Password start is 1-based.
	read := func(start int64) string {
		out := make([]byte, length)
		for i := int64(0); i < length; i++ {
			out[i] = charAt(start - 1 + i)
		}
		return string(out)
	}

	fmt.Println("Part 1:", read(start))
	fmt.Println("Part 2:", read(start+100000000000000))
}
