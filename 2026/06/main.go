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

	// The middle light is equidistant from A, B and C: distance (N-1)
	// where the corner-to-corner distance is 2(N-1).
	half := dA[b] / 2
	for n := range adj {
		if dA[n] == half && dB[n] == half && dC[n] == half {
			fmt.Println(n)
			return
		}
	}
	fmt.Fprintln(os.Stderr, "no middle light found")
	os.Exit(1)
}
