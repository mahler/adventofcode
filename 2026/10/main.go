package main

import (
	"bufio"
	"fmt"
	"math/big"
	"os"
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

func main() {
	path := "input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	prod := big.NewInt(1)
	for i, g := range readRegions(path) {
		v := solveRegion(g)
		fmt.Printf("region %d: %d\n", i+1, v)
		prod.Mul(prod, big.NewInt(int64(v)))
	}
	fmt.Println(prod)
}
