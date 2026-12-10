package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"slices"
	"time"

	. "github.com/agimenez/adventofcode/utils"
)

var (
	debug bool
)

func dbg(f string, v ...any) {
	if debug {
		fmt.Printf(f+"\n", v...)
	}
}

func init() {
	flag.BoolVar(&debug, "debug", false, "enable debug")
}

func main() {
	flag.Parse()

	lines := ParseInput(os.Stdin)
	//dbg("lines: %#v", lines)

	part1, part2, dur1, dur2 := solve(lines)
	log.Printf("Part 1 (%v): %v\n", dur1, part1)
	log.Printf("Part 2 (%v): %v\n", dur2, part2)

}

func solve(lines []string) (int, int, time.Duration, time.Duration) {
	var now time.Time
	var dur [2]time.Duration

	now = time.Now()
	part1 := solve1(lines)
	dur[0] = time.Since(now)

	now = time.Now()
	part2 := solve2(lines)
	dur[1] = time.Since(now)

	return part1, part2, dur[0], dur[1]

}

var traces map[rune][]Point = map[rune][]Point{
	'|': {P0.Up(), P0.Down()},
	'-': {P0.Left(), P0.Right()},
	'F': {P0.Down(), P0.Right()},
	'7': {P0.Down(), P0.Left()},
	'L': {P0.Up(), P0.Right()},
	'J': {P0.Up(), P0.Left()},
}

func solve1(s []string) int {
	res := 0

	g := NewGridFromStr(s)
	dbg("%v", g)
	progress := true
	for progress {
		progress = placeTile(g, nil)

	}

	res = printTimes(g)

	dbg("%v", g)
	return res
}

func printTimes(g Grid) int {
	res := 0
	base := map[rune]int{
		'|': 2,
		'-': 3,
		'F': 5,
		'7': 7,
		'L': 11,
		'J': 13,
	}

	for p, r := range g.All() {
		if v, ok := base[r]; ok {
			res += v * (1 + p.Y + 1000*p.X)
		}
	}

	return res
}

func placeTile(g Grid, forbiddenDirs map[Point]Set[Point]) bool {
	progress := false
	for p, r := range g.All() {
		if r != '.' {
			continue
		}
		// For each of the candidate trace, test all its neighbours for compatibility
		validTraces := []rune{}
		for trace := range traces {
			// All the connection sets should be true
			if fits(g, p, trace, forbiddenDirs) {
				validTraces = append(validTraces, trace)
			}
		}

		// Exactly 1 match: that's the right one to add
		if len(validTraces) == 1 {
			g.SetRune(p, validTraces[0])
			progress = true
		}

	}

	return progress
}

var dirs4 = []Point{P0.Up(), P0.Right(), P0.Down(), P0.Left()}

func fits(g Grid, p Point, trace rune, forbiddenDirs map[Point]Set[Point]) bool {
	conns := traces[trace]
	for _, dir := range dirs4 {
		// This candidate shape is trying to connect into this direction
		connects := slices.Contains(conns, dir)
		if connects && forbiddenDirs[p].Contains(dir) {
			return false
		}

		n := g.GetRune(p.Sum(dir))
		switch n {
		case '.': // Undecided, so it can fit
		case '#', 0: // obstacle/offgrid
			if connects {
				return false
			}

		default: // Any other existing tile
			if connects != slices.Contains(traces[n], dir.Neg()) {
				return false
			}

		}

	}

	return true
}

func solve2(s []string) int {
	res := 0
	dbg("========== PART 2 ===========")
	g := NewGridFromStr(s)
	dbg("%v", g)

	forbiddenDirs := map[Point]Set[Point]{}

	forbid := func(p, dir Point) {
		if forbiddenDirs[p] == nil {
			forbiddenDirs[p] = NewSet[Point]()
		}

		forbiddenDirs[p].Add(dir)
	}

	prevDamaged := 0
	for {
		damaged := fillAllPossibleTiles(g, forbiddenDirs)
		if damaged == prevDamaged {
			break
		}
		prevDamaged = damaged

		// Once filled all possible tiles like in part 1:
		// - Walk every chain of known traces, finding the two damaged tiles at the ends
		// - If those two tiles are next to each other, they can't connect to each other
		visited := NewSet[Point]()
		for p, r := range g.All() {
			if _, ok := visited[p]; ok {
				continue
			}

			// Functioning trace
			if _, ok := traces[r]; !ok {
				continue
			}

			ends := walk(g, p, visited)
			dbg("Ends found: %v", ends)
			if len(ends) != 2 || ends[0] == ends[1] {
				continue
			}

			// They are next to each other, closing a loop
			// At this stage closing a loop means closing a subset of the path; otherwise we'd have
			// found this case (where asingle tile can connect two adjacent) in the
			// fillAllPossibleTiles call.
			dir := ends[1].Sub(ends[0])
			if dir.ManhattanDistance(P0) != 1 {
				continue
			}

			forbid(ends[0], dir)
			forbid(ends[1], dir.Neg())

		}

	}
	dbg("%v", g)
	res = printTimes(g)

	return res
}

// BFS to walk a chain until a damaged tile id reached
func walk(g Grid, start Point, seen Set[Point]) []Point {
	res := []Point{}

	queue := []Point{start}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		r := g.GetRune(cur)
		if r == '.' {
			res = append(res, cur)
			continue
		}

		// Functioning trace
		dirs, ok := traces[r]
		if !ok {
			continue
		}

		// This tile has been already processed
		if !seen.Add(cur) {
			continue
		}

		// Now add this traces' next tiles. We can add both directions since the "seen" set will
		// take care of repetitions. This we we don't need to track "where we came from"
		for _, dir := range dirs {
			queue = append(queue, cur.Sum(dir))
		}

	}

	return res
}

func fillAllPossibleTiles(g Grid, forbiddenDirs map[Point]Set[Point]) int {
	progress := true
	for progress {
		progress = placeTile(g, forbiddenDirs)
	}

	damaged := 0
	g.MapFunc(func(r rune) {
		if r == '.' {
			damaged++
		}
	})

	return damaged
}
