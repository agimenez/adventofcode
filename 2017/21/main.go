package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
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

	rules := processInput(s)
	g := str2grid(".#./..#/###")
	g = enhance(g, rules, 5)
	dbg("Out:\n%v", g)
	g.MapFunc(func(r rune) {
		if r == '#' {
			res++
		}
	})

	dbg("")
	return res
}

func enhance(g Grid, rules map[string]Grid, i int) Grid {
	for i > 0 {
		var div int
		if g.Height()%2 == 0 {
			div = 2
		} else {
			div = 3
		}

		numBlocks := g.Height() / div
		newSize := numBlocks * (div + 1)
		newGrid := NewGrid(newSize, newSize)
		dbg("Original grid (div %d):\n%v", div, g)
		for bx := range numBlocks {
			for by := range numBlocks {
				dbg("|=> Block (%v %v)", bx, by)
				// Process the block at (bx,by), then transform and copy the values to newGrid
				var b strings.Builder
				for origY := range div {
					if origY > 0 {
						b.WriteRune('/')
					}
					for origX := range div {
						srcP := NewPoint(bx*div+origX, by*div+origY)
						dbg("GetRune (%v) -> %c", srcP, g.GetRune(srcP))
						b.WriteRune(g.GetRune(srcP))

					}
				}

				trans := rules[b.String()]
				dbg("|=> Block (%d, %d): %q => %q", bx, by, b.String(), grid2str(trans))
				// Copy the new block onto newGrid
				for dx := range trans.Width() {
					for dy := range trans.Height() {
						dstP := NewPoint(bx*trans.Width()+dx, by*trans.Height()+dy)
						dbg("|===> Copy %v -> %v (%c)", dstP, NewPoint(dx, dy), trans.GetRune(NewPoint(dx, dy)))
						newGrid.SetRune(dstP, trans.GetRune(NewPoint(dx, dy)))
						dbg("%v", newGrid)
					}

				}

				dbg("|==> BUILT SO FAR\n%v==", newGrid)

			}
		}
		g = newGrid
		i--

	}

	return g
}

func processInput(s []string) map[string]Grid {
	rules := map[string]Grid{}
	for _, l := range s {
		parts := strings.Split(l, " => ")
		dst := str2grid(parts[1])

		// Now, from the initial source string, compute all different orientations and store them as
		// other sources that can get transformed into this destination
		src := str2grid(parts[0])
		for _, f := range Orientations {
			res := src.Transform(f)
			rules[grid2str(res)] = dst
			dbg("%s => %s", grid2str(res), parts[1])
		}
	}

	return rules
}

func grid2str(g Grid) string {
	var b strings.Builder
	for y := 0; y < g.Height(); y++ {
		if y > 0 {
			b.WriteRune('/')
		}
		for x := 0; x < g.Width(); x++ {
			b.WriteRune(g.GetRune(NewPoint(x, y)))
		}
	}

	return b.String()
}

func str2grid(s string) Grid {
	sout := strings.Split(s, "/")
	return NewGridFromStr(sout)
}

func solve2(s []string) int {
	res := 0
	dbg("========== PART 2 ===========")
	rules := processInput(s)
	g := str2grid(".#./..#/###")
	g = enhance(g, rules, 18)
	dbg("Out:\n%v", g)
	g.MapFunc(func(r rune) {
		if r == '#' {
			res++
		}
	})

	return res
}
