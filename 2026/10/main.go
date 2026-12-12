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

// Better heuristic: actual distance to the closest shelter
func shelterDists(g Grid, start []Point) map[Point]int {
	queue := slices.Clone(start)
	dist := map[Point]int{}
	for _, s := range start {
		dist[s] = 0
	}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		for n := range g.AdjacentPoints(cur, false) {
			if _, ok := dist[n]; ok || g.GetRune(n) == '#' {
				continue
			}

			dist[n] = dist[cur] + 1
			queue = append(queue, n)
		}

	}

	return dist
}

func solve2(s []string) int {
	res := 1

	start := 0
	dbg("========== PART 2 ===========")
	for i := range s {
		if s[i] == "" || i == len(s)-1 {
			end := i
			if i == len(s)-1 {
				end = i + 1
			}

			region := s[start:end]

			robots := []Point{}
			shelters := []Point{}
			maze := NewGridFromStrFunc(region, func(p Point, r rune) rune {
				if r == '@' {
					robots = append(robots, p)
				}

				if r == 'S' {
					shelters = append(shelters, p)
				}

				return r

			})
			dists := shelterDists(maze, shelters)
			moves := getBroadcastMoves(maze, robots, shelters, dists)
			dbg("Found %d moves", moves)
			start = i + 1

			res *= moves

		}

	}
	return res
}

// State for the broadcast is the position of all the robots, and a []Point can't be used in a map
// (for tracking the visited), so transform the point slice into an array (which is comparable)
type StateKey struct {
	pos [16]Point
	n   int
}

func NewStateKey(ps []Point) StateKey {
	var k StateKey
	if len(ps) > len(k.pos) {
		panic(fmt.Sprintf("StateKey overflow (got %d, max: %d", len(ps), len(k.pos)))
	}
	copy(k.pos[:], ps)
	k.n = len(ps)

	return k
}

func (sk StateKey) points() []Point {
	return sk.pos[:sk.n]
}

type BroadcastState struct {
	pos      StateKey
	steps    int
	priority int
}

var broadcastLess = func(a, b BroadcastState) bool {
	return a.priority < b.priority
}

var dirs4 = []Point{P0.Up(), P0.Right(), P0.Down(), P0.Left()}

func getBroadcastMoves(maze Grid, robots []Point, shelters []Point, dists map[Point]int) int {
	queue := NewPriorityQueue(broadcastLess)
	start := NewStateKey(robots)
	queue.Push(BroadcastState{start, 0, estimateCost(robots, dists)})
	best := map[StateKey]int{start: 0}
	dbg("%v", best)

	for queue.Len() > 0 {
		cur := queue.Pop()

		// Since our PriorityQueue implementation does not support the Update operation (indices are
		// not tracked), then duplicate KeyStates can be pushed to the queue (with different
		// priorities), so here we just discard the stale ones (with higher cost than the best we
		// already have).
		if cur.steps > best[cur.pos] {
			continue
		}

		if allRobotsinShelters(maze, cur.pos) {
			return cur.steps
		}

		for _, dir := range dirs4 {
			next := MoveAll(maze, cur.pos, dir)
			cost := cur.steps + 1

			// no improvement, cost is already higher than recorded best
			if v, ok := best[next]; ok && v <= cost {
				continue
			}

			best[next] = cost
			bs := BroadcastState{
				pos:      next,
				steps:    cost,
				priority: cost + estimateCost(next.points(), dists),
			}

			queue.Push(bs)
		}

	}

	return -1
}

func estimateCost(robots []Point, dist map[Point]int) int {
	res := 0
	for _, r := range robots {
		res = max(res, dist[r])
	}

	return res
}

func MoveAll(g Grid, sk StateKey, dir Point) StateKey {
	robots := sk.points()
	for i, r := range robots {
		dst := r.Sum(dir)
		if g.GetRune(dst) == '#' || g.OutOfBounds(dst) {
			continue
		}

		robots[i] = dst
	}

	return NewStateKey(robots)
}

func allRobotsinShelters(g Grid, robots StateKey) bool {
	for _, r := range robots.points() {
		if g.GetRune(r) != 'S' {
			return false
		}
	}

	return true
}
