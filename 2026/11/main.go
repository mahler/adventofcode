package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func run(lines []string, acc int64) int64 {
	for _, ln := range lines {
		f := strings.Fields(ln)
		// forms: acc = acc + X [if acc < Y]   |   acc = X - acc [if acc > Y]
		if len(f) < 5 {
			continue
		}
		if len(f) >= 9 && f[5] == "if" {
			y, _ := strconv.ParseInt(f[8], 10, 64)
			if f[7] == "<" && !(acc < y) || f[7] == ">" && !(acc > y) {
				continue
			}
		}
		if f[2] == "acc" {
			x, _ := strconv.ParseInt(f[4], 10, 64)
			acc += x
		} else {
			x, _ := strconv.ParseInt(f[2], 10, 64)
			acc = x - acc
		}
	}
	return acc
}

func main() {
	path := "input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	f, err := os.Open(path)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer f.Close()
	var lines []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if t := strings.TrimSpace(sc.Text()); t != "" {
			lines = append(lines, t)
		}
	}
	fmt.Println(run(lines, 2026))
}
