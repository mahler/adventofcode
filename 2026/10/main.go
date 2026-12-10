package main

import (
	"bufio"
	"fmt"
	"math/big"
	"os"
	"sort"
	"strings"
)

type pt struct{ r, c int }

var dirs = []pt{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

func readRegions(path string) [][]string {
	f, err := os.Open(path)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer f.Close()
	var regs [][]string
	var cur []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		t := strings.TrimRight(sc.Text(), "\r \t")
		if t == "" {
			if len(cur) > 0 {
				regs = append(regs, cur)
				cur = nil
			}
			continue
		}
		cur = append(cur, t)
	}
	if len(cur) > 0 {
		regs = append(regs, cur)
	}
	return regs
}

// bfs returns distance from src to dst avoiding blocked tiles (-1 if unreachable).
func bfs(g []string, src, dst pt, blocked map[pt]bool) int {
	dist := map[pt]int{src: 0}
	q := []pt{src}
	for len(q) > 0 {
		p := q[0]
		q = q[1:]
		if p == dst {
			return dist[p]
		}
		for _, d := range dirs {
			n := pt{p.r + d.r, p.c + d.c}
			if n.r < 0 || n.r >= len(g) || n.c < 0 || n.c >= len(g[n.r]) || g[n.r][n.c] == '#' || blocked[n] {
				continue
			}
			if _, ok := dist[n]; !ok {
				dist[n] = dist[p] + 1
				q = append(q, n)
			}
		}
	}
	return -1
}

func solveRegion(g []string) int {
	var robots, shelters []pt
	for r, row := range g {
		for c, ch := range row {
			if ch == '@' {
				robots = append(robots, pt{r, c})
			} else if ch == 'S' {
				shelters = append(shelters, pt{r, c})
			}
		}
	}
	n := len(robots)
	d := make([][]int, n)
	for i := range robots {
		d[i] = make([]int, len(shelters))
		for j := range shelters {
			d[i][j] = bfs(g, robots[i], shelters[j], nil)
		}
	}
	// Min-cost assignment of robots to distinct shelters (bitmask DP over shelters).
	const inf = 1 << 30
	m := len(shelters)
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, 1<<m)
		for j := range dp[i] {
			dp[i][j] = inf
		}
	}
	dp[0][0] = 0
	for i := 0; i < n; i++ {
		for mask := 0; mask < 1<<m; mask++ {
			if dp[i][mask] >= inf {
				continue
			}
			for j := 0; j < m; j++ {
				if mask&(1<<j) == 0 && d[i][j] >= 0 {
					if v := dp[i][mask] + d[i][j]; v < dp[i+1][mask|1<<j] {
						dp[i+1][mask|1<<j] = v
					}
				}
			}
		}
	}
	best := inf
	bestMask := 0
	for mask := 0; mask < 1<<m; mask++ {
		if dp[n][mask] < best {
			best, bestMask = dp[n][mask], mask
		}
	}
	a := make([]int, n)
	mask := bestMask
	for i := n; i > 0; i-- {
		for j := 0; j < m; j++ {
			if mask&(1<<j) != 0 && d[i-1][j] >= 0 && dp[i-1][mask&^(1<<j)] < inf && dp[i-1][mask&^(1<<j)]+d[i-1][j] == dp[i][mask] {
				a[i-1] = j
				mask &^= 1 << j
				break
			}
		}
	}
	// Feasibility: robots walk one at a time along shortest paths that avoid the other robots.
	failed := map[int]bool{}
	var try func(done int) bool
	try = func(done int) bool {
		if done == 1<<n-1 {
			return true
		}
		if failed[done] {
			return false
		}
		for i := 0; i < n; i++ {
			if done&(1<<i) != 0 {
				continue
			}
			blocked := map[pt]bool{}
			for k := 0; k < n; k++ {
				if k == i {
					continue
				}
				if done&(1<<k) != 0 {
					blocked[shelters[a[k]]] = true
				} else {
					blocked[robots[k]] = true
				}
			}
			if bfs(g, robots[i], shelters[a[i]], blocked) == d[i][a[i]] && try(done|1<<i) {
				return true
			}
		}
		failed[done] = true
		return false
	}
	if try(0) {
		return best
	}
	fmt.Fprintln(os.Stderr, "warning: lower bound not shown achievable by sequential moves")
	return best
}

// broadcast: every instruction moves all robots that can move. A robot is blocked by walls and by
// robots that stay put; robots in a line moving the same way advance together.
var chainMode = true

type compGraph struct {
	next [][4]int32 // transitions per direction
	dist []int32    // distance to a goal state (-1 = unreachable)
	cur  int32      // id of the start state
}

func solveBroadcast(g []string) int {
	H := len(g)
	W := 0
	for _, row := range g {
		if len(row) > W {
			W = len(row)
		}
	}
	wall := func(r, c int) bool {
		return r < 0 || r >= H || c >= len(g[r]) || c < 0 || g[r][c] == '#'
	}
	isShelter := func(v int) bool { return g[v/W][v%W] == 'S' }
	// Split the open tiles into connected components; they only interact through the shared instruction.
	comp := make([]int, H*W)
	for i := range comp {
		comp[i] = -1
	}
	var starts [][]int
	nc := 0
	for r := 0; r < H; r++ {
		for c := 0; c < len(g[r]); c++ {
			if wall(r, c) || comp[r*W+c] >= 0 {
				continue
			}
			var robots []int
			stack := []int{r*W + c}
			comp[r*W+c] = nc
			for len(stack) > 0 {
				v := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				if g[v/W][v%W] == '@' {
					robots = append(robots, v)
				}
				for _, d := range dirs {
					nr, ncc := v/W+d.r, v%W+d.c
					if !wall(nr, ncc) && comp[nr*W+ncc] < 0 {
						comp[nr*W+ncc] = nc
						stack = append(stack, nr*W+ncc)
					}
				}
			}
			nc++
			if len(robots) > 0 {
				sort.Ints(robots)
				starts = append(starts, robots)
			}
		}
	}
	key := func(p []int) string {
		b := make([]byte, 0, len(p)*3)
		for _, v := range p {
			b = append(b, byte(v), byte(v>>8), byte(v>>16))
		}
		return string(b)
	}
	move := func(p []int, d pt) []int {
		n := len(p)
		idx := make([]int, n)
		for i := range idx {
			idx[i] = i
		}
		occ := map[int]bool{}
		for _, v := range p {
			occ[v] = true
		}
		res := append([]int(nil), p...)
		if chainMode {
			proj := func(v int) int { return (v/W)*d.r + (v%W)*d.c }
			sort.Slice(idx, func(a, b int) bool { return proj(p[idx[a]]) > proj(p[idx[b]]) })
		}
		for _, i := range idx {
			r, c := p[i]/W, p[i]%W
			nr, ncc := r+d.r, c+d.c
			if wall(nr, ncc) || occ[nr*W+ncc] {
				continue
			}
			if chainMode {
				delete(occ, p[i])
			}
			occ[nr*W+ncc] = true
			res[i] = nr*W + ncc
		}
		sort.Ints(res)
		return res
	}
	// Build each component's full state graph and its exact distance-to-goal table.
	graphs := make([]*compGraph, len(starts))
	for ci, st := range starts {
		ids := map[string]int32{key(st): 0}
		states := [][]int{st}
		var next [][4]int32
		for i := 0; i < len(states); i++ {
			var tr [4]int32
			for di, d := range dirs {
				q := move(states[i], d)
				k := key(q)
				id, ok := ids[k]
				if !ok {
					id = int32(len(states))
					ids[k] = id
					states = append(states, q)
				}
				tr[di] = id
			}
			next = append(next, tr)
		}
		n := len(states)
		rev := make([][]int32, n)
		for i := 0; i < n; i++ {
			for _, j := range next[i] {
				rev[j] = append(rev[j], int32(i))
			}
		}
		dist := make([]int32, n)
		var q []int32
		for i := range dist {
			dist[i] = -1
			all := true
			for _, v := range states[i] {
				if !isShelter(v) {
					all = false
					break
				}
			}
			if all {
				dist[i] = 0
				q = append(q, int32(i))
			}
		}
		for len(q) > 0 {
			v := q[0]
			q = q[1:]
			for _, u := range rev[v] {
				if dist[u] < 0 {
					dist[u] = dist[v] + 1
					q = append(q, u)
				}
			}
		}
		if dist[0] < 0 {
			return -1
		}
		graphs[ci] = &compGraph{next: next, dist: dist}
	}
	// A* over the product of components; h = the hardest single component (admissible and consistent).
	nCo := len(graphs)
	hOf := func(s []int32) int {
		h := 0
		for i, id := range s {
			if v := int(graphs[i].dist[id]); v > h {
				h = v
			}
		}
		return h
	}
	enc := func(s []int32) string {
		b := make([]byte, 0, nCo*4)
		for _, v := range s {
			b = append(b, byte(v), byte(v>>8), byte(v>>16), byte(v>>24))
		}
		return string(b)
	}
	dec := func(k string) []int32 {
		s := make([]int32, nCo)
		for i := range s {
			s[i] = int32(k[4*i]) | int32(k[4*i+1])<<8 | int32(k[4*i+2])<<16 | int32(k[4*i+3])<<24
		}
		return s
	}
	startS := make([]int32, nCo)
	type ent struct {
		k string
		g int
	}
	best := map[string]int{enc(startS): 0}
	buckets := map[int][]ent{}
	f0 := hOf(startS)
	buckets[f0] = []ent{{enc(startS), 0}}
	for f := f0; ; f++ {
		for len(buckets[f]) > 0 {
			e := buckets[f][len(buckets[f])-1]
			buckets[f] = buckets[f][:len(buckets[f])-1]
			if best[e.k] != e.g {
				continue
			}
			s := dec(e.k)
			h := hOf(s)
			if h == 0 {
				return e.g
			}
			for di := 0; di < 4; di++ {
				t := make([]int32, nCo)
				for i, id := range s {
					t[i] = graphs[i].next[id][di]
				}
				k := enc(t)
				if old, ok := best[k]; ok && old <= e.g+1 {
					continue
				}
				best[k] = e.g + 1
				nf := e.g + 1 + hOf(t)
				buckets[nf] = append(buckets[nf], ent{k, e.g + 1})
			}
		}
		delete(buckets, f)
		if len(buckets) == 0 {
			return -1
		}
	}
}

func main() {
	path := "input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	if len(os.Args) > 2 && os.Args[2] == "nochain" {
		chainMode = false
	}
	p1, p2 := big.NewInt(1), big.NewInt(1)
	for i, g := range readRegions(path) {
		v1 := solveRegion(g)
		v2 := solveBroadcast(g)
		fmt.Printf("region %d: part1=%d part2=%d\n", i+1, v1, v2)
		p1.Mul(p1, big.NewInt(int64(v1)))
		p2.Mul(p2, big.NewInt(int64(v2)))
	}
	fmt.Println("Part 1:", p1)
	fmt.Println("Part 2:", p2)
}
