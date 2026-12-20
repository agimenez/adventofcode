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

type Room struct {
	Name      rune
	Recursive Grid
	Mundane   Grid
}

func solve1(s []string) int {
	res := 0

	rooms := parseRooms(s)

	sum := summary(rooms, 'T', 9)
	res = sum[SidePair{PLeft, PRight}]

	return res
}

// SidePair represents a pair of sides of each tile/room
type SidePair struct{ In, Out Point }

// Summary is the subset of visited nodes (with cost) but only for the openings at the sides.
type Summary map[SidePair]int

// Key is the memoization key for the recursive summaries
type Key struct {
	Room  rune
	Level int
}

var cache = map[Key]Summary{}

type State struct {
	Pos    Point
	SideIn Point
	Cost   int
}

var sides = []Point{PLeft, PUp, PRight, PDown}

func summary(rooms map[rune]Room, room rune, level int) Summary {
	if s, ok := cache[Key{room, level}]; ok {
		return s
	}

	res := Summary{}
	if level == 0 {
		res = level0(rooms[room])
		cache[Key{room, level}] = res
		return res
	}

	grid := rooms[room].Recursive

	for _, side := range sides {
		start := opening(grid, side)
		queue := []State{{Pos: start, SideIn: side, Cost: 0}}
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]

			childId := grid.GetRune(cur.Pos)
			childSummary := summary(rooms, childId, level-1)
			for pair, cost := range childSummary {
				if pair.In != cur.SideIn {
					continue
				}

				nextPos := cur.Pos.Sum(pair.Out)
				if grid.OutOfBounds(nextPos) {
					// left the parent through the side pair.Out
					res[SidePair{side, pair.Out}] = cur.Cost + cost
					continue
				}

				queue = append(queue, State{
					Pos:    nextPos,
					SideIn: pair.Out.Neg(),
					Cost:   cur.Cost + cost + 1, // tile traversal counts as another step
				})

			}

		}
	}

	cache[Key{room, level}] = res

	return res
}

func level0(room Room) Summary {
	sum := Summary{}

	for _, in := range sides {
		start := opening(room.Mundane, in)
		if room.Mundane.GetRune(start) != '.' {
			continue
		}

		dist := bfs(room.Mundane, start)
		for _, out := range sides {
			if out == in {
				continue
			}

			if d, ok := dist[opening(room.Mundane, out)]; ok {
				sum[SidePair{in, out}] = d
			}
		}
	}

	return sum

}

// opening returns the Point at the middle of the side of a grid
func opening(g Grid, side Point) Point {
	switch side {
	case PUp:
		return NewPoint(g.Width()/2, 0)
	case PDown:
		return NewPoint(g.Width()/2, g.Height()-1)
	case PLeft:
		return NewPoint(0, g.Height()/2)
	case PRight:
		return NewPoint(g.Width()-1, g.Height()/2)
	}

	panic(fmt.Sprintf("Unknown side: %v", side))
}

func bfs(g Grid, start Point) map[Point]int {
	dist := map[Point]int{start: 0}
	queue := []Point{start}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		for p := range g.AdjacentPoints(cur, false) {
			if _, ok := dist[p]; g.GetRune(p) == '#' || ok {
				continue
			}

			dist[p] = dist[cur] + 1
			queue = append(queue, p)
		}
	}

	return dist
}

func parseRooms(s []string) map[rune]Room {
	rooms := map[rune]Room{}
	for i := 0; i < len(s); {
		if s[i] == "" {
			i++
			continue
		}

		// header: Room "T":
		var c rune
		fmt.Sscanf(s[i], `Room "%c":`, &c)
		i++
		r := Room{Name: c}

		// skip blank lines
		for s[i] == "" {
			i++
		}

		// Read template (recursive)
		r.Recursive, i = readBlock(s, i)

		// skip blank lines
		for s[i] == "" {
			i++
		}

		// Read mundane (immediate)
		r.Mundane, i = readBlock(s, i)

		rooms[c] = r
	}

	return rooms
}

func readBlock(s []string, start int) (Grid, int) {
	end := start
	for end < len(s) && s[end] != "" {
		end++
	}

	return NewGridFromStr(s[start:end]), end
}

func solve2(s []string) int {
	res := 0
	dbg("========== PART 2 ===========")

	return res
}
