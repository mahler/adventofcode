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
	// possible shapes bitmask per cell
	poss := make([][]uint8, h)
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
	// set of "has direction d" values possible for a cell: bit0 = false possible, bit1 = true possible
	hasVals := func(r, c, d int) int {
		if r < 0 || r >= h || c < 0 || c >= w || lines[r][c] == '#' {
			return 1 // only "no connection"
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
	lines := read(path)
	fmt.Println("Part 1:", solve(lines))
	ans, n := solve2(lines)
	if n == 0 {
		fmt.Println("Part 2: no solution")
		return
	}
	fmt.Println("Part 2:", ans)
	if n > 1 {
		fmt.Println("(note: more than one valid loop exists; first found is used)")
	}
}

type trailEnt struct{ kind, idx, old int } // kind 0: edge state, 1: end[], 2: yes counter

type solver struct {
	h, w, total int
	lines       []string
	st          []int8 // per edge: 0 unknown, 1 yes, 2 no. edge id = cell*2 (right) or cell*2+1 (down)
	end         []int
	yes         int
	trail       []trailEnt
	queue       []int
	solutions   int
	limit       int
	best        []int8
}

func (s *solver) edge(r, c, d int) int {
	switch d {
	case 0:
		if r == 0 {
			return -1
		}
		return ((r-1)*s.w+c)*2 + 1
	case 1:
		if c == s.w-1 {
			return -1
		}
		return (r*s.w + c) * 2
	case 2:
		if r == s.h-1 {
			return -1
		}
		return (r*s.w+c)*2 + 1
	default:
		if c == 0 {
			return -1
		}
		return (r*s.w + c - 1) * 2
	}
}

func (s *solver) ends(e int) (int, int) {
	cell := e / 2
	if e%2 == 0 {
		return cell, cell + 1
	}
	return cell, cell + s.w
}

func (s *solver) setEnd(i, v int) {
	s.trail = append(s.trail, trailEnt{1, i, s.end[i]})
	s.end[i] = v
}

func (s *solver) set(e int, val int8) bool {
	if e < 0 {
		return val == 2
	}
	if s.st[e] == val {
		return true
	}
	if s.st[e] != 0 {
		return false
	}
	s.trail = append(s.trail, trailEnt{0, e, int(s.st[e])})
	s.st[e] = val
	a, b := s.ends(e)
	s.queue = append(s.queue, a, b)
	if val == 2 {
		return true
	}
	s.trail = append(s.trail, trailEnt{2, 0, s.yes})
	s.yes++
	ea, eb := s.end[a], s.end[b]
	if ea == b {
		return s.yes == s.total // closing the loop is only valid as the very last edge
	}
	s.setEnd(ea, eb)
	s.setEnd(eb, ea)
	// forbid an edge directly joining the two new path ends (premature cycle)
	if s.yes+1 != s.total {
		ra, ca := ea/s.w, ea%s.w
		for d := 0; d < 4; d++ {
			nr, nc := ra+dr[d], ca+dc[d]
			if nr == eb/s.w && nc == eb%s.w {
				e2 := s.edge(ra, ca, d)
				if e2 >= 0 && s.st[e2] == 0 {
					if !s.set(e2, 2) {
						return false
					}
				}
			}
		}
	}
	return true
}

func (s *solver) undo(mark int) {
	for len(s.trail) > mark {
		t := s.trail[len(s.trail)-1]
		s.trail = s.trail[:len(s.trail)-1]
		switch t.kind {
		case 0:
			s.st[t.idx] = int8(t.old)
		case 1:
			s.end[t.idx] = t.old
		case 2:
			s.yes = t.old
		}
	}
	s.queue = s.queue[:0]
}

func (s *solver) check(cell int) bool {
	r, c := cell/s.w, cell%s.w
	if s.lines[r][c] == '#' {
		return true
	}
	y, u := 0, 0
	for d := 0; d < 4; d++ {
		e := s.edge(r, c, d)
		if e < 0 {
			continue
		}
		switch s.st[e] {
		case 1:
			y++
		case 0:
			u++
		}
	}
	if y > 2 || y+u < 2 {
		return false
	}
	if y == 2 && u > 0 {
		for d := 0; d < 4; d++ {
			e := s.edge(r, c, d)
			if e >= 0 && s.st[e] == 0 && !s.set(e, 2) {
				return false
			}
		}
	} else if y < 2 && y+u == 2 {
		for d := 0; d < 4; d++ {
			e := s.edge(r, c, d)
			if e >= 0 && s.st[e] == 0 && !s.set(e, 1) {
				return false
			}
		}
	}
	return true
}

func (s *solver) propagate() bool {
	for len(s.queue) > 0 {
		cell := s.queue[len(s.queue)-1]
		s.queue = s.queue[:len(s.queue)-1]
		if !s.check(cell) {
			s.queue = s.queue[:0]
			return false
		}
	}
	return true
}

func (s *solver) search() {
	if !s.propagate() {
		return
	}
	if s.yes == s.total {
		s.solutions++
		if s.solutions == 1 {
			s.best = append([]int8(nil), s.st...)
		}
		return
	}
	// choose an undecided edge, preferring cells with few options
	bestCell, bestScore := -1, 100
	for cell := 0; cell < s.h*s.w; cell++ {
		r, c := cell/s.w, cell%s.w
		if s.lines[r][c] == '#' {
			continue
		}
		y, u := 0, 0
		for d := 0; d < 4; d++ {
			e := s.edge(r, c, d)
			if e >= 0 {
				if s.st[e] == 1 {
					y++
				} else if s.st[e] == 0 {
					u++
				}
			}
		}
		if y < 2 && u > 0 {
			score := u*10 - y
			if score < bestScore {
				bestScore, bestCell = score, cell
			}
		}
	}
	if bestCell < 0 {
		return
	}
	r, c := bestCell/s.w, bestCell%s.w
	e := -1
	for d := 0; d < 4; d++ {
		if x := s.edge(r, c, d); x >= 0 && s.st[x] == 0 {
			e = x
			break
		}
	}
	for _, val := range []int8{1, 2} {
		mark := len(s.trail)
		if s.set(e, val) {
			s.search()
		}
		s.undo(mark)
		if s.solutions >= s.limit {
			return
		}
	}
}

func solve2(lines []string) (int64, int) {
	h, w := len(lines), len(lines[0])
	s := &solver{h: h, w: w, lines: lines, st: make([]int8, h*w*2), end: make([]int, h*w), limit: 2}
	for i := range s.end {
		s.end[i] = i
	}
	for r := 0; r < h; r++ {
		for c := 0; c < w; c++ {
			if lines[r][c] != '#' {
				s.total++
			}
		}
	}
	ok := true
	for r := 0; r < h && ok; r++ {
		for c := 0; c < w && ok; c++ {
			ch := lines[r][c]
			for d := 0; d < 4; d++ {
				e := s.edge(r, c, d)
				nr, nc := r+dr[d], c+dc[d]
				blocked := ch == '#' || nr < 0 || nr >= h || nc < 0 || nc >= w || lines[nr][nc] == '#'
				if blocked {
					ok = ok && s.set(e, 2)
				} else if cn, known := conn[ch]; known {
					if cn[d] {
						ok = ok && s.set(e, 1)
					} else {
						ok = ok && s.set(e, 2)
					}
				}
			}
		}
	}
	if !ok {
		return 0, 0
	}
	for cell := 0; cell < h*w; cell++ {
		s.queue = append(s.queue, cell)
	}
	s.search()
	if s.solutions == 0 {
		return 0, 0
	}
	var total int64
	for r := 0; r < h; r++ {
		for c := 0; c < w; c++ {
			if lines[r][c] == '#' {
				continue
			}
			var dirs [4]bool
			for d := 0; d < 4; d++ {
				if e := s.edge(r, c, d); e >= 0 && s.best[e] == 1 {
					dirs[d] = true
				}
			}
			for _, sh := range shapes {
				if conn[sh] == dirs {
					total += cost[sh] * int64(1+r+1000*c)
				}
			}
		}
	}
	return total, s.solutions
}
