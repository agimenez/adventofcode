package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"slices"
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

	g := Graph{}
	for _, l := range s {
		ids := strings.Split(l, "-")
		for conn := range strings.SplitSeq(ids[1], ",") {
			g.AddEdge(ids[0], conn)
		}
	}

	res = ToInt(g.MiddleLight())
	dbg("%d nodes", len(g))

	dbg("")
	return res
}

type Graph map[string]Set[string]

func (g Graph) MiddleLight() string {
	res := ""
	// The middle light should be the one at half the max distance from the corners
	// Considering a corner (only 2 connections), the middle light will be one that is maxDist/2,
	// but those are the ones in the diagonal. Using an adjacent corner (a node in maxDist/2, but
	// with 2 connections too), the intersection will be the middle light.
	var l1 string
	for l1 = range g {
		if len(g[l1]) == 2 {
			break
		}
	}

	// Get the distances to all other nodes
	dists, maxDist := g.BFS(l1)
	dbg("Dists from %v (max %d): %v", l1, maxDist, dists)

	// filter only the ones with maxDist/2, and get one corner from those (2 connections)
	nodes := NewSet[string]()
	var corner string
	for k, v := range dists {
		if v == maxDist/2 {
			nodes.Add(k)

			if len(g[k]) == 2 {
				corner = k
			}
		}
	}
	dbg("Filtered (corner: %v): %v", corner, nodes)
	dists, _ = g.BFS(corner)
	nodesCorner := NewSet[string]()
	for k, v := range dists {
		if v == maxDist/2 {
			nodesCorner.Add(k)
		}
	}

	middle := nodes.Intersect(nodesCorner)

	// The intersection set only has one element
	res = slices.Collect(middle.All())[0]

	return res
}

func (g Graph) BFS(start string) (map[string]int, int) {
	dist := map[string]int{start: 0}
	queue := []string{start}
	maxDist := 0

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		maxDist = Max(maxDist, dist[cur])

		for next := range g[cur] {
			if _, ok := dist[next]; !ok {
				dist[next] = dist[cur] + 1
				queue = append(queue, next)
			}
		}
	}

	return dist, maxDist
}

func (g Graph) AddEdge(n1, n2 string) {
	if g[n1] == nil {
		g[n1] = NewSet[string]()
	}

	if g[n2] == nil {
		g[n2] = NewSet[string]()
	}

	g[n1].Add(n2)
	g[n2].Add(n1)
}

func solve2(s []string) int {
	res := 0
	dbg("========== PART 2 ===========")

	return res
}
