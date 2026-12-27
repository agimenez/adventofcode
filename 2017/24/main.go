package main

import (
	"flag"
	"fmt"
	"iter"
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

	inventory := []component{}

	for _, l := range s {
		ports := strings.Split(l, "/")
		p1 := ToInt(ports[0])
		p2 := ToInt(ports[1])
		p := component{ports: [2]int{p1, p2}, strength: p1 + p2}

		inventory = append(inventory, p)
	}

	res = BestBridge(inventory, NewSet[int](), 0)

	dbg("")
	return res
}

func (c component) String() string {
	return fmt.Sprintf("%d/%d", c.ports[0], c.ports[1])
}

// BestBridge get the strongest bridge that are buildable from port.
func BestBridge(inv []component, seen Set[int], port int) int {
	best := 0

	for i, c := range CompatibleComponents(inv, port) {
		dbg("|=> Checking Compatible with port %d: %v", port, c)
		if seen.Contains(i) {
			continue
		}

		seen.Add(i)
		s := c.strength + BestBridge(inv, seen, c.ports[1])
		seen.Remove(i)
		best = max(best, s)
	}

	return best

}

// BestLongestBridge get the length and strength of the longest and strongest bridge that are
// buildable from port.
func BestLongestBridge(inv []component, seen Set[int], port int) (int, int) {
	best := 0
	longest := 0

	for i, c := range CompatibleComponents(inv, port) {
		dbg("|=> Checking Compatible with port %d: %v", port, c)
		if seen.Contains(i) {
			continue
		}

		seen.Add(i)
		l, s := BestLongestBridge(inv, seen, c.ports[1])
		seen.Remove(i)

		l++
		s += c.strength

		if l > longest {
			// If we get a longer bridge, then the strength becomes that of the longest bridge
			// (could be lower than the previous "best")
			best = s
			longest = l
		} else if l == longest {
			// Same length: then strongest bridge wins
			best = max(best, s)
		}
	}

	return longest, best

}

// Compatible checks compatibility of c with the port.c might need to be inverted, so return the
// "correct shape" of c2 if compatible
func Compatible(port int, c component) (component, bool) {
	switch port {
	case c.ports[0]:
		return c, true
	case c.ports[1]:
		return c.Flip(), true
	}

	return component{}, false
}

func CompatibleComponents(inv []component, port int) iter.Seq2[int, component] {
	return func(yield func(int, component) bool) {
		for i, c := range inv {
			c, ok := Compatible(port, c)
			if !ok {
				continue
			}

			if !yield(i, c) {
				return
			}
		}
	}
}

type component struct {
	ports    [2]int
	strength int
}

func (c component) Equals(cur component) bool {
	return c == cur || c.Flip() == cur
}

func (c component) Flip() component {
	c.ports[0], c.ports[1] = c.ports[1], c.ports[0]

	return c
}

func solve2(s []string) int {
	res := 0
	dbg("========== PART 2 ===========")
	inventory := []component{}

	for _, l := range s {
		ports := strings.Split(l, "/")
		p1 := ToInt(ports[0])
		p2 := ToInt(ports[1])
		p := component{ports: [2]int{p1, p2}, strength: p1 + p2}

		inventory = append(inventory, p)
	}

	_, res = BestLongestBridge(inventory, NewSet[int](), 0)

	return res
}
