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

	return res
}
