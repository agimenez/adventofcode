package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"time"

	// . "github.com/agimenez/adventofcode/utils"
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

	p, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic("could not read input")
	}
	lines := strings.Split(string(p), "\n")
	lines = lines[:len(lines)-1]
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

func runProgram(s string) int {
	res := 0
	pattern := "roygbvroygbv"
	mem := make(map[rune]map[rune]int, len(pattern)/2)
	cur := 'r'

	for _, c := range s {
		init := strings.IndexRune(pattern, cur)
		dist := strings.IndexRune(pattern[init+1:], c)+1
		dbg("Dist %c -> %c: %v", cur, c, dist)
		if mem[cur] == nil {
			mem[cur] = make(map[rune]int)
		}
		mem[cur][c] = dist
		dbg("Distances map: %+v", mem)

		res += dist

		cur = c
	}

	return res
}

func solve1(s []string) int {
	res := 0

	res = runProgram(s[0])

	dbg("")
	return res
}

func solve2(s []string) int {
	res := 0
	dbg("========== PART 2 ===========")

	return res
}
