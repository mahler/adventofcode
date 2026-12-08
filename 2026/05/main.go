package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type button func(v int64) int64

func parseButtons(s string) []button {
	re := regexp.MustCompile(`\[([^\]]+)\]`)
	var btns []button
	for _, m := range re.FindAllStringSubmatch(s, -1) {
		tok := strings.TrimSpace(m[1])
		switch {
		case tok == "oct":
			btns = append(btns, func(v int64) int64 {
				n, _ := strconv.ParseInt(strconv.FormatInt(v, 8), 10, 64)
				return n
			})
		case tok == "bksp":
			btns = append(btns, func(v int64) int64 {
				str := strconv.FormatInt(v, 10)
				str = str[:len(str)-1]
				if str == "" {
					return 0
				}
				n, _ := strconv.ParseInt(str, 10, 64)
				return n
			})
		case strings.Contains(tok, "->"):
			parts := strings.SplitN(tok, "->", 2)
			a, b := parts[0], parts[1]
			btns = append(btns, func(v int64) int64 {
				str := strings.ReplaceAll(strconv.FormatInt(v, 10), a, b)
				n, _ := strconv.ParseInt(str, 10, 64)
				return n
			})
		case strings.HasPrefix(tok, "*"):
			a, _ := strconv.ParseInt(tok[1:], 10, 64)
			btns = append(btns, func(v int64) int64 { return v * a })
		case strings.HasPrefix(tok, "/"):
			a, _ := strconv.ParseInt(tok[1:], 10, 64)
			btns = append(btns, func(v int64) int64 {
				if a == 0 {
					return v
				}
				return v / a
			})
		default:
			digits := tok
			btns = append(btns, func(v int64) int64 {
				str := digits
				if v != 0 {
					str = strconv.FormatInt(v, 10) + digits
				}
				n, _ := strconv.ParseInt(str, 10, 64)
				return n
			})
		}
	}
	return btns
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

	seen := map[int64]bool{0: true}
	frontier := map[int64]bool{0: true}
	for step := 0; step < 3; step++ {
		next := map[int64]bool{}
		for v := range frontier {
			for _, b := range btns {
				next[b(v)] = true
			}
		}
		for v := range next {
			seen[v] = true
		}
		frontier = next
	}

	var sum int64
	for v := range seen {
		sum += v
	}
	fmt.Println(sum)
}
