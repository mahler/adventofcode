package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func bfs(adj map[string]map[string]bool, start string) map[string]int {
	dist := map[string]int{start: 0}
	queue := []string{start}
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		for v := range adj[u] {
			if _, ok := dist[v]; !ok {
				dist[v] = dist[u] + 1
				queue = append(queue, v)
			}
		}
	}
	return dist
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

	adj := map[string]map[string]bool{}
	link := func(a, b string) {
		if adj[a] == nil {
			adj[a] = map[string]bool{}
		}
		if adj[b] == nil {
			adj[b] = map[string]bool{}
		}
		adj[a][b] = true
		adj[b][a] = true
	}

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "-", 2)
		if len(parts) != 2 {
			continue
		}
		id := strings.TrimSpace(parts[0])
		for _, o := range strings.Split(parts[1], ",") {
			o = strings.TrimSpace(o)
			if o != "" {
				link(id, o)
			}
		}
	}

	// Corners of the grid are the lights with exactly two connections.
	var corners []string
	for n, nb := range adj {
		if len(nb) == 2 {
			corners = append(corners, n)
		}
	}
	if len(corners) != 4 {
		fmt.Fprintln(os.Stderr, "expected 4 corners, found", len(corners))
		os.Exit(1)
	}

	// A and B: opposite corners (farthest apart). C: any other corner.
	a := corners[0]
	dA := bfs(adj, a)
	b := a
	for _, c := range corners {
		if dA[c] > dA[b] {
			b = c
		}
	}
	c := ""
	for _, x := range corners {
		if x != a && x != b {
			c = x
			break
		}
	}
	dB := bfs(adj, b)
	dC := bfs(adj, c)

	// Part 1: the middle light is equidistant from A, B and C.
	half := dA[b] / 2
	for n := range adj {
		if dA[n] == half && dB[n] == half && dC[n] == half {
			fmt.Println("Part 1:", n)
			break
		}
	}

	// Part 2: embed the grid with A at (0,0), B at (N-1,N-1), C at (0,N-1).
	// dA = r+c and dC = r+(N-1-c), so r and c follow directly.
	type pt struct{ x, y int }
	pos := map[string]pt{}
	for n := range adj {
		pos[n] = pt{(dA[n] + dC[n] - half) / 2, (dA[n] - dC[n] + half) / 2}
	}

	targets := map[string]pt{
		"1": {47, 30},
		"2": {29, 59},
		"3": {56, 35},
	}
	query := "2026"

	// The 8 rotations/reflections as 2x2 matrices {a, b, c, d}.
	mats := [][4]int{
		{1, 0, 0, 1}, {-1, 0, 0, 1}, {1, 0, 0, -1}, {-1, 0, 0, -1},
		{0, 1, 1, 0}, {0, -1, 1, 0}, {0, 1, -1, 0}, {0, -1, -1, 0},
	}
	for _, m := range mats {
		apply := func(p pt) pt { return pt{m[0]*p.x + m[1]*p.y, m[2]*p.x + m[3]*p.y} }
		p1 := apply(pos["1"])
		t := pt{targets["1"].x - p1.x, targets["1"].y - p1.y}
		place := func(id string) pt {
			p := apply(pos[id])
			return pt{p.x + t.x, p.y + t.y}
		}
		ok := true
		for id, want := range targets {
			if place(id) != want {
				ok = false
				break
			}
		}
		if ok {
			r := place(query)
			fmt.Printf("Part 2: %d,%d\n", r.x, r.y)
			return
		}
	}
	fmt.Fprintln(os.Stderr, "no orientation matches the given coordinates")
	os.Exit(1)
}
