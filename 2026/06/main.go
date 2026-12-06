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
	debug    bool
	testmode bool
)

func dbg(f string, v ...any) {
	if debug {
		fmt.Printf(f+"\n", v...)
	}
}

func init() {
	flag.BoolVar(&debug, "debug", false, "enable debug")
	flag.BoolVar(&testmode, "test-anchors", false, "Use test anchors")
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

	// I can't even think of the solution for this one on my own, so resorted to Reddit.
	// This seems to be https://en.wikipedia.org/wiki/Trilateration
	// https://www.reddit.com/r/adventofcode/comments/1ye7rmb/2026_day_6_untangling_visualization/
	// https://www.reddit.com/r/adventofcode/s/fBJGg7r7FK
	//
	// So the idea is to anchor 2 adjacent corners, and set them at coordinates (0,0), and (W,0)
	// (where W is the width of the grid).
	//
	// Then for each node, get its coordinates by trilaterating with the distances from those known
	// corners. This gives us a base position, and then find positions for the anchor nodes. Then
	// find the transformations that make them translate to those required positions.
	g := Graph{}
	for _, l := range s {
		ids := strings.Split(l, "-")
		for conn := range strings.SplitSeq(ids[1], ",") {
			g.AddEdge(ids[0], conn)
		}
	}

	var corner1 string
	for corner1 = range g {
		if len(g[corner1]) == 2 {
			break
		}
	}

	// Get the distances to all other nodes
	dists1, maxDist := g.BFS(corner1)
	W := maxDist / 2

	// Get the adjacent corner and distances from it
	var corner2 string
	for k, v := range dists1 {
		if v == W && len(g[k]) == 2 {
			corner2 = k
			break
		}
	}
	dists2, _ := g.BFS(corner2)
	for node, dist := range dists1 {
		dbg("Node %q: dist(%q,%q) = %v,%v", node, corner1, corner2, dist, dists2[node])
	}

	var anchors map[string]Point
	var query string
	if testmode {
		anchors = map[string]Point{
			"1": NewPoint(11, 20),
			"2": NewPoint(10, 22),
			"3": NewPoint(12, 20),
		}
		query = "7"
	} else {
		anchors = map[string]Point{
			"1": NewPoint(47, 30),
			"2": NewPoint(29, 59),
			"3": NewPoint(56, 35),
		}
		query = "2026"
	}

	// Now find the base coordinates of each node using the formulas to get the distances:
	// d1 = (x - 0) + (y - 0) => d1 = x + y
	// d2 = (W - x) + (y - 0) => d2 = W - x + y
	// Solving the system of equations we have:
	// x = (d1 - d2 + W) / 2
	// y = (d1 + d2 - W) / 2
	coords := map[string]Point{}
	for _, node := range []string{"1", "2", "3", query} {
		x := (dists1[node] - dists2[node] + W) / 2
		y := (dists1[node] + dists2[node] - W) / 2
		dbg("Found node %q at (%v,%v)", node, x, y)
		coords[node] = NewPoint(x, y)
	}

	// To find the transformations, find the "difference vectors" between the sets of anchors and
	// the current coordinates. Those vectors will need some transformation to go from the vectors
	// in my coordinates to the anchors'. That transformation operations will need to be applied to
	// the "query" node.
	diffs := []Point{}
	diffTargets := []Point{}
	for _, pair := range [][2]string{{"2", "1"}, {"3", "1"}} {
		node1 := coords[pair[0]]
		node2 := coords[pair[1]]
		diffs = append(diffs, node1.Sub(node2))
		dbg("OUR: -> %v | %v: %v", node1, node2, node1.Sub(node2))

		node1 = anchors[pair[0]]
		node2 = anchors[pair[1]]
		diffTargets = append(diffTargets, node1.Sub(node2))
		dbg("ANC: -> %v | %v: %v", node1, node2, node1.Sub(node2))
	}

	dbg("Diffs: %v", diffs)
	dbg("Diff2: %v", diffTargets)

	dbg("Current %q: %v", query, coords[query])

	// Now find the transformation (the change needed to get both "diffs" to be the same as
	// "diffTargets"
	var transformFunc func(p Point) Point
	for _, t := range Orientations {
		found := true
		for diffNum := range diffs {
			cur := diffs[diffNum]
			target := diffTargets[diffNum]
			res := t(cur)
			if res != target {
				found = false
				break
			}
		}

		if found {
			transformFunc = t
			break
		}
	}

	// Choose one known anchor and calculate the offset to transform our query
	target := transformFunc(coords["1"])
	offset := anchors["1"].Sub(target)
	fmt.Printf("Part2: %v\n", transformFunc(coords[query]).Sum(offset))

	return res

}
