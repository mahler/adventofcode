package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// Every instruction is a linear equation over the unknown coordinates:
//   X is at c         ->  X = c
//   Y is d from X     ->  Y - X = d
//   Z is between X,Y  ->  2Z - X - Y = 0
// We solve the whole system with Gaussian elimination (x and y share the
// same matrix, so they are carried as two right-hand-side columns).

const eps = 1e-9

func num(s string) float64 {
	v, _ := strconv.ParseFloat(strings.TrimPrefix(s, "+"), 64)
	return v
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

	reAt := regexp.MustCompile(`^([A-Z]+) is at ([+-]?\d+),([+-]?\d+)$`)
	reFrom := regexp.MustCompile(`^([A-Z]+) is ([+-]?\d+),([+-]?\d+) from ([A-Z]+)$`)
	reBetween := regexp.MustCompile(`^([A-Z]+) is between ([A-Z]+) and ([A-Z]+)$`)

	ix := map[string]int{}
	id := func(n string) int {
		if i, ok := ix[n]; ok {
			return i
		}
		ix[n] = len(ix)
		return ix[n]
	}

	type eq struct {
		coef   map[int]float64
		bx, by float64
	}
	var eqs []eq

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if m := reAt.FindStringSubmatch(line); m != nil {
			eqs = append(eqs, eq{map[int]float64{id(m[1]): 1}, num(m[2]), num(m[3])})
		} else if m := reFrom.FindStringSubmatch(line); m != nil {
			c := map[int]float64{}
			c[id(m[1])] += 1
			c[id(m[4])] -= 1
			eqs = append(eqs, eq{c, num(m[2]), num(m[3])})
		} else if m := reBetween.FindStringSubmatch(line); m != nil {
			c := map[int]float64{}
			c[id(m[1])] += 2
			c[id(m[2])] -= 1
			c[id(m[3])] -= 1
			eqs = append(eqs, eq{c, 0, 0})
		}
	}

	n := len(ix)
	m := len(eqs)
	a := make([][]float64, m)
	for r, e := range eqs {
		a[r] = make([]float64, n+2)
		for c, v := range e.coef {
			a[r][c] = v
		}
		a[r][n] = e.bx
		a[r][n+1] = e.by
	}

	// Reduced row echelon form with partial pivoting.
	pivotRow := make([]int, n)
	for i := range pivotRow {
		pivotRow[i] = -1
	}
	row := 0
	for col := 0; col < n && row < m; col++ {
		best := row
		for r := row + 1; r < m; r++ {
			if math.Abs(a[r][col]) > math.Abs(a[best][col]) {
				best = r
			}
		}
		if math.Abs(a[best][col]) < eps {
			continue
		}
		a[row], a[best] = a[best], a[row]
		p := a[row][col]
		for c := col; c < n+2; c++ {
			a[row][c] /= p
		}
		for r := 0; r < m; r++ {
			if r == row || a[r][col] == 0 {
				continue
			}
			factor := a[r][col]
			for c := col; c < n+2; c++ {
				a[r][c] -= factor * a[row][c]
			}
		}
		pivotRow[col] = row
		row++
	}

	// A location is determined if its pivot row has no free-variable terms.
	query := func(name string) (float64, float64, bool) {
		col, ok := ix[name]
		if !ok || pivotRow[col] < 0 {
			return 0, 0, false
		}
		r := pivotRow[col]
		for c := 0; c < n; c++ {
			if c != col && pivotRow[c] < 0 && math.Abs(a[r][c]) > eps {
				return 0, 0, false
			}
		}
		return a[r][n], a[r][n+1], true
	}

	format := func(v float64) string {
		if math.Abs(v-math.Round(v)) < 1e-6 {
			v = math.Round(v)
		}
		return strconv.FormatFloat(v, 'f', -1, 64)
	}

	for i, name := range []string{"SHOVEL", "X"} {
		x, y, ok := query(name)
		if !ok {
			fmt.Printf("Part %d: %s could not be determined\n", i+1, name)
			continue
		}
		fmt.Printf("Part %d: %s,%s\n", i+1, format(x), format(y))
	}
}
