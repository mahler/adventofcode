package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type instr struct {
	sub  bool  // false: acc = acc + x ; true: acc = x - acc
	x    int64 // operand
	cond int   // 0 none, -1 "acc < y", +1 "acc > y"
	y    int64
}

func parse(lines []string) []instr {
	var prog []instr
	for _, ln := range lines {
		f := strings.Fields(ln)
		if len(f) < 5 {
			continue
		}
		var in instr
		if f[2] == "acc" {
			in.x, _ = strconv.ParseInt(f[4], 10, 64)
		} else {
			in.sub = true
			in.x, _ = strconv.ParseInt(f[2], 10, 64)
		}
		if len(f) >= 9 && f[5] == "if" {
			in.y, _ = strconv.ParseInt(f[8], 10, 64)
			if f[7] == "<" {
				in.cond = -1
			} else {
				in.cond = 1
			}
		}
		prog = append(prog, in)
	}
	return prog
}

func (in instr) holds(acc int64) bool {
	return in.cond == 0 || (in.cond < 0 && acc < in.y) || (in.cond > 0 && acc > in.y)
}

func run(prog []instr, acc int64) int64 {
	for _, in := range prog {
		if !in.holds(acc) {
			continue
		}
		if in.sub {
			acc = in.x - acc
		} else {
			acc += in.x
		}
	}
	return acc
}

// ---- Part 2: work backwards from 2026, tracking the set of possible accumulator values as intervals ----

type iv struct{ lo, hi int64 }

func norm(s []iv) []iv {
	sort.Slice(s, func(i, j int) bool { return s[i].lo < s[j].lo })
	var out []iv
	for _, v := range s {
		if v.lo > v.hi {
			continue
		}
		if n := len(out); n > 0 && v.lo <= out[n-1].hi+1 {
			if v.hi > out[n-1].hi {
				out[n-1].hi = v.hi
			}
		} else {
			out = append(out, v)
		}
	}
	return out
}

func clip(s []iv, lo, hi int64) []iv {
	var out []iv
	for _, v := range s {
		if v.lo < lo {
			v.lo = lo
		}
		if v.hi > hi {
			v.hi = hi
		}
		if v.lo <= v.hi {
			out = append(out, v)
		}
	}
	return out
}

const big = int64(1) << 60

// preimage of the output set s under one instruction
func preimage(in instr, s []iv) []iv {
	g := make([]iv, 0, len(s))
	for _, v := range s {
		if in.sub {
			g = append(g, iv{in.x - v.hi, in.x - v.lo}) // a = x - out
		} else {
			g = append(g, iv{v.lo - in.x, v.hi - in.x}) // a = out - x
		}
	}
	g = norm(g)
	if in.cond == 0 {
		return g
	}
	// instruction applied where the condition holds, skipped (identity) elsewhere
	var condLo, condHi, noLo, noHi int64
	if in.cond < 0 {
		condLo, condHi, noLo, noHi = -big, in.y-1, in.y, big
	} else {
		condLo, condHi, noLo, noHi = in.y+1, big, -big, in.y
	}
	res := clip(g, condLo, condHi)
	res = append(res, clip(s, noLo, noHi)...)
	return norm(res)
}

func countInputs(prog []instr, target int64) int64 {
	s := []iv{{target, target}}
	for i := len(prog) - 1; i >= 0; i-- {
		s = preimage(prog[i], s)
	}
	var n int64
	for _, v := range s {
		n += v.hi - v.lo + 1
	}
	return n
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
	prog := parse(lines)
	fmt.Println("Part 1:", run(prog, 2026))
	fmt.Println("Part 2:", countInputs(prog, 2026))
}
