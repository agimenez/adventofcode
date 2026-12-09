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

func solve1(s []string) int {
	res := 0

	traces := map[rune][]Point{
		'|': {P0.Up(), P0.Down()},
		'-': {P0.Left(), P0.Right()},
		'F': {P0.Down(), P0.Right()},
		'7': {P0.Down(), P0.Left()},
		'L': {P0.Up(), P0.Right()},
		'J': {P0.Up(), P0.Left()},
	}
	g := NewGridFromStr(s)
	dbg("%v", g)
	dbg("%v", traces)
	progress := true
	for progress {
		progress = placeTile(g, traces)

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

func placeTile(g Grid, traces map[rune][]Point) bool {
	progress := false
	for p, r := range g.All() {
		if r == '.' {
			dbg("p = %v, r = %c", p, r)
			// For each of the candidate trace, test all its neighbours for compatibility
			validTraces := []rune{}
			for trace, conns := range traces {
				// All the connection sets should be true
				valid := true
				for _, connDir := range conns {
					dest := p.Sum(connDir)

					// If one of the directions goes out of bounds, then this trace is not valid
					if g.OutOfBounds(dest) {
						valid = false
						break

					}

					neighbourTile := g.GetRune(dest)
					if neighbourTile == '#' {
						valid = false
						break
					}

					// We are now checking neigbours with actual tiles (good or damaged)
					// Damaged ones ('.') act as free variables, so they are always valid
					if neighbourTile == '.' {
						continue
					}

					dbg("Found candidate neighbour at %v: %c", dest, neighbourTile)

					// Now check if the neighbour connects back in the oppossite direction
					if !slices.Contains(traces[neighbourTile], connDir.Neg()) {
						valid = false
						break
					}

				}

				// Reject a neighbour that is not connected, but has a connection pointing towards
				// it. For example:
				// F.7# -> This rejects cass like FF7
				for n := range g.AdjacentPoints(p, false) {
					dir := n.Sub(p) // get direction
					// We have already considered those, so skip
					if slices.Contains(conns, dir) {
						continue
					}

					neighbourTile := g.GetRune(n)
					if slices.Contains(traces[neighbourTile], dir.Neg()) {
						valid = false
						break
					}

				}

				if valid {
					validTraces = append(validTraces, trace)
				}
			}

			// Exactly 1 match: that's the right one to add
			if len(validTraces) == 1 {
				g.SetRune(p, validTraces[0])
				progress = true
			}

		}

	}

	return progress
}

func solve2(s []string) int {
	res := 0
	dbg("========== PART 2 ===========")

	return res
}
