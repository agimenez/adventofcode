package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	. "github.com/agimenez/adventofcode/utils"
)

var (
	debug bool
)

func dbg(f string, v ...interface{}) {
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

	for y := 0; y < len(s); y++ {
		for x := 0; x < len(s[0]); x++ {
			// NOTE: This can be optimised by returning the "next x found"
			// and starting the next iteration from there, instead of going 1 at a time
			// when we know there is no '#' there
			res += numSquares(s, y, x)
		}

	}

	dbg("")
	return res
}

func numSquares(s []string, y, x int) int {

	res := 0
	if s[y][x] != '#' {
		return 0
	}

	dbg("S (%d,%d): %q", y, x, s[y])

	for dist := 1; x+dist < len(s[y]); dist++ {
		xLoc := x + dist
		if s[y][xLoc] != '#' {
			continue
		}
		dbg(" -> Found at %d, dist: %d", xLoc, dist)

		if y+dist >= len(s) {
			continue
		}

		// Check if (y+dist, x) is also a '#'
		if s[y+dist][x] != '#' {
			continue
		}

		// Check if (y+dist, x+dist) is also a '#'
		if s[y+dist][xLoc] != '#' {
			continue
		}

		dbg(" -> YAS")
		res++
	}

	dbg("(%d,%d): %q: %d squares\n", y, x, s[y], res)
	return res
}

func solve2(s []string) int {
	res := 0
	dbg("========== PART 2 ===========")

	g := NewGridFromStr(s)
	for y := 0; y < g.Height(); y++ {
		for x := 0; x < g.Width(); x++ {
			p := Point{Y: y, X: x}
			if g.GetRune(p) != '#' {
				continue
			}
			res += numSquaresAll(g, p)
		}
	}

	return res
}

// This is mostly duplicated from numSquares(), but I want to try a different approach for part 2
func numSquaresAll(g Grid, p Point) int {
	res := 0

	// Find the candidates on > x, and > y. If one is found, get the rotated vectors to find the
	// runes of the square. If any of them are not '#', then it's not a square
	for y := p.Y; y < g.Height(); y++ {
		for x := p.X + 1; x < g.Width(); x++ {
			cur := Point{Y: y, X: x}
			if g.GetRune(cur) != '#' {
				continue
			}

			vector := cur.Sub(p)
			dbg("Starting search from %v (%c)", p, g.GetRune(p))
			dbg(" > Found candidate: %v, vector: %v", cur, vector)

			// Now we have a direction vector from p to cur. Rotate 90 CW and sum the resulting
			// vector to check if there's another tree
			vector = vector.Rotate90CW()
			cur = cur.Sum(vector)
			if g.GetRune(cur) != '#' {
				continue
			}

			// We have 3 trees. Do the same and check the last one
			vector = vector.Rotate90CW()
			cur = cur.Sum(vector)
			if g.GetRune(cur) != '#' {
				continue
			}

			// If we got here, then we got a square
			res++
		}
	}

	return res
}
