package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// A button returns the new value and false if the press is invalid.
type button func(v int64) (int64, bool)

func atoi(s string) (int64, bool) {
	n, err := strconv.ParseInt(s, 10, 64)
	return n, err == nil
}

func parseButtons(s string) []button {
	re := regexp.MustCompile(`\[([^\]]+)\]`)
	var btns []button
	for _, m := range re.FindAllStringSubmatch(s, -1) {
		tok := strings.TrimSpace(m[1])
		switch {
		case tok == "oct":
			btns = append(btns, func(v int64) (int64, bool) {
				return atoi(strconv.FormatInt(v, 8))
			})
		case tok == "bksp":
			btns = append(btns, func(v int64) (int64, bool) {
				str := strconv.FormatInt(v, 10)
				str = str[:len(str)-1]
				if str == "" {
					return 0, true
				}
				return atoi(str)
			})
		case strings.Contains(tok, "->"):
			parts := strings.SplitN(tok, "->", 2)
			a, b := parts[0], parts[1]
			btns = append(btns, func(v int64) (int64, bool) {
				return atoi(strings.ReplaceAll(strconv.FormatInt(v, 10), a, b))
			})
		case strings.HasPrefix(tok, "*"):
			a, ok := atoi(tok[1:])
			if !ok {
				continue
			}
			btns = append(btns, func(v int64) (int64, bool) {
				if a != 0 && v > (1<<62)/a {
					return 0, false
				}
				return v * a, true
			})
		case strings.HasPrefix(tok, "/"):
			a, ok := atoi(tok[1:])
			if !ok || a == 0 {
				continue
			}
			btns = append(btns, func(v int64) (int64, bool) { return v / a, true })
		default:
			digits := tok
			btns = append(btns, func(v int64) (int64, bool) {
				if v == 0 {
					return atoi(digits)
				}
				return atoi(strconv.FormatInt(v, 10) + digits)
			})
		}
	}
	return btns
}

// reachable returns the sum of distinct numbers reachable.
// maxSteps < 0 means unlimited; limit > 0 caps the displayed value
// (a press that would exceed it does nothing).
func reachable(btns []button, maxSteps int, limit int64) int64 {
	seen := map[int64]bool{0: true}
	frontier := []int64{0}
	for step := 0; len(frontier) > 0 && (maxSteps < 0 || step < maxSteps); step++ {
		var next []int64
		for _, v := range frontier {
			for _, b := range btns {
				r, ok := b(v)
				if !ok || (limit > 0 && r > limit) {
					continue // button does nothing
				}
				if !seen[r] {
					seen[r] = true
					next = append(next, r)
				}
			}
		}
		frontier = next
	}
	var sum int64
	for v := range seen {
		sum += v
	}
	return sum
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
	btns := parseButtons(string(data))

	fmt.Println("Part 1:", reachable(btns, 3, 0))
	fmt.Println("Part 2:", reachable(btns, -1, 9999))
}
