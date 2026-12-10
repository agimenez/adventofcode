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
	dbg("lines: %#v", lines)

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
	res := 1

	start := 0
	for i := range s {
		// End of region
		dbg("Line: %v", s[i])
		if s[i] == "" || i == len(s)-1 {
			end := i
			if i == len(s)-1 {
				end = i + 1
			}

			region := s[start:end]

			robots := []Point{}
			maze := NewGridFromStrFunc(region, func(p Point, r rune) rune {
				if r == '@' {
					robots = append(robots, p)
				}

				return r

			})
			moves := getMoves(maze, robots)
			dbg("Found %d moves", moves)
			start = i + 1

			res *= moves

		}
	}

	dbg("")
	return res
}

func getMoves(maze Grid, robots []Point) int {
	res := 0
	for _, robot := range robots {
		moves := bfs(maze, robot, 'S')
		dbg("R %v = %d moves", robot, moves)
		res += moves
	}

	return res
}

type state struct {
	pos   Point
	steps int
}

func bfs(g Grid, robot Point, shelter rune) int {
	queue := []state{{robot, 0}}
	visited := NewSet[Point]()

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		if g.GetRune(cur.pos) == shelter {
			return cur.steps
		}

		for n := range g.AdjacentPoints(cur.pos, false) {
			if !visited.Add(n) || g.GetRune(n) == '#' {
				continue
			}

			queue = append(queue, state{n, cur.steps + 1})
		}

	}

	return -1
}

func solve2(s []string) int {
	res := 0
	dbg("========== PART 2 ===========")

	return res
}
