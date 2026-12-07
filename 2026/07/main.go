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

func solve(lines []string) (Point, int, time.Duration, time.Duration) {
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

// This one is similar to 2015/07
func solve1(s []string) Point {
	backup := backup{
		resolvedLocations: map[string]Point{},
		resolve:           map[string]resolveFunc{},
	}

	for _, l := range s {
		backup.AddInstruction(l)
	}

	return backup.resolve["SHOVEL"]()
}

type resolveFunc func() Point

type backup struct {
	resolvedLocations map[string]Point
	resolve           map[string]resolveFunc
}

func (b backup) AddInstruction(l string) {
	parts := strings.Fields(l)
	dest := parts[0]

	// A is at x,y
	if parts[2] == "at" {
		p := NewPointFromStr(parts[3])
		b.resolvedLocations[dest] = p
		b.resolve[dest] = func() Point { return p }
		return
	}

	// A is x,y from B
	if parts[3] == "from" {
		resolve := func() Point {
			if r, ok := b.resolvedLocations[dest]; ok {
				return r
			}

			diff := NewPointFromStr(parts[2])
			ref := b.resolve[parts[4]]()

			res := ref.Sum(diff)
			b.resolvedLocations[dest] = res

			return res
		}

		b.resolve[dest] = resolve

		return
	}

	// A is between B and C
	if parts[2] == "between" {
		resolve := func() Point {
			if r, ok := b.resolvedLocations[dest]; ok {
				return r
			}

			v1 := b.resolve[parts[3]]()
			v2 := b.resolve[parts[5]]()

			diff := v2.Sub(v1)
			diff = diff.Div(2)

			res := v1.Sum(diff)
			b.resolvedLocations[dest] = res

			return res

		}

		b.resolve[dest] = resolve

		return

	}

	// <o> PANIK
	panic("Unknown instruction: " + l)
}

func solve2(s []string) int {
	dbg("========== PART 2 ===========")

	backup := backup{
		resolvedLocations: map[string]Point{},
		resolve:           map[string]resolveFunc{},
	}

	for _, l := range s {
		backup.AddInstruction(l)
	}

	return backup.resolve["X"]()
}
