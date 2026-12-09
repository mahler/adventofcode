package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// directions: 0=up,1=right,2=down,3=left
var dr = [4]int{-1, 0, 1, 0}
var dc = [4]int{0, 1, 0, -1}

var shapes = []byte{'|', '-', 'F', '7', 'L', 'J'}
var conn = map[byte][4]bool{
	'|': {true, false, true, false},
	'-': {false, true, false, true},
	'F': {false, true, true, false},
	'7': {false, false, true, true},
	'L': {true, true, false, false},
	'J': {true, false, false, true},
}
var cost = map[byte]int64{'|': 2, '-': 3, 'F': 5, '7': 7, 'L': 11, 'J': 13}

func solve(lines []string) int64 {
	h := len(lines)
	w := len(lines[0])
	poss := make([][]uint8, h) // bitmask of possible shapes per cell
	for r := range poss {
		poss[r] = make([]uint8, w)
		for c := 0; c < w; c++ {
			ch := lines[r][c]
			switch ch {
			case '#':
				poss[r][c] = 0
			case '.':
				poss[r][c] = 63
			default:
				for i, s := range shapes {
					if s == ch {
						poss[r][c] = 1 << i
					}
				}
			}
		}
	}
	// bit0 = "no connection in direction d" possible, bit1 = "connection" possible
	hasVals := func(r, c, d int) int {
		if r < 0 || r >= h || c < 0 || c >= w || lines[r][c] == '#' {
			return 1
		}
		v := 0
		for i, s := range shapes {
			if poss[r][c]&(1<<i) != 0 {
				if conn[s][d] {
					v |= 2
				} else {
					v |= 1
				}
			}
		}
		return v
	}
	for changed := true; changed; {
		changed = false
		for r := 0; r < h; r++ {
			for c := 0; c < w; c++ {
				if lines[r][c] == '#' {
					continue
				}
				for i, s := range shapes {
					if poss[r][c]&(1<<i) == 0 {
						continue
					}
					ok := true
					for d := 0; d < 4 && ok; d++ {
						nv := hasVals(r+dr[d], c+dc[d], (d+2)%4)
						bit := 1
						if conn[s][d] {
							bit = 2
						}
						if nv&bit == 0 {
							ok = false
						}
					}
					if !ok {
						poss[r][c] &^= 1 << i
						changed = true
					}
				}
			}
		}
	}
	var total int64
	for r := 0; r < h; r++ {
		for c := 0; c < w; c++ {
			m := poss[r][c]
			if m != 0 && m&(m-1) == 0 {
				for i, s := range shapes {
					if m == 1<<i {
						total += cost[s] * int64(1+r+1000*c)
					}
				}
			}
		}
	}
	return total
}

func read(path string) []string {
	f, err := os.Open(path)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer f.Close()
	var lines []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		if t := strings.TrimSpace(sc.Text()); t != "" {
			lines = append(lines, t)
		}
	}
	return lines
}

func main() {
	path := "input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	fmt.Println(solve(read(path)))
}
