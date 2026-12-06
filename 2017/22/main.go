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

	g := NewGridFromStr(s)
	dir := P0.Up()
	cur := NewPoint(g.Width()/2, g.Height()/2)
	for burst := 0; burst < 10_000; burst++ {
		node := g.GetRune(cur)
		var ch rune
		if node == '#' {
			dir = dir.TurnRight()
			ch = '.'
		} else {
			dir = dir.TurnLeft()
			ch = '#'
			res++
		}
		g.SetRune(cur, ch)

		cur = cur.Sum(dir)
	}

	dbg("")
	return res
}

func solve2(s []string) int {
	res := 0
	dbg("========== PART 2 ===========")
	g := NewGridFromStr(s)
	dir := P0.Up()
	cur := NewPoint(g.Width()/2, g.Height()/2)
	for burst := 0; burst < 10_000_000; burst++ {
		node := g.GetRune(cur)
		var ch rune
		switch node {
		case '#': // infected -> flagged (turn right)
			dir = dir.TurnRight()
			ch = 'x'
		case 'x': // flagged -> clean (reverse)
			dir = dir.Neg()
			ch = '.'
		case 'o': // weakened -> infected (do not turn)
			ch = '#'
			res++
		case '.': // clean -> weakened (turn left)
			fallthrough
		default:
			dir = dir.TurnLeft()
			ch = 'o'

		}
		g.SetRune(cur, ch)
		cur = cur.Sum(dir)
	}

	return res
}
