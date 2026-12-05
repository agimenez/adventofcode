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

	for _, barcode := range s {
		res += shortestSequence(barcode)
	}

	dbg("")
	return res
}

func shortestSequence(barcode string) int {
	res := 0

	dbg("=BARCODE %q", barcode)
	for groupLen := 1; groupLen <= len(barcode); groupLen++ {
		candidate := barcode[:groupLen]
		dbg("|-> CAND: %q", candidate)
		if candidateFits(candidate, barcode) {
			dbg("|-> YES (%q)", candidate)
			return groupLen
		}

	}

	return res
}

func candidateFits(candidate string, barcode string) bool {
	dbg("|---> CHECK barcode %q: candidate: %q", barcode, candidate)
	candBytes := []byte(candidate)
	for i, b := range barcode {
		pos := i % len(candidate)
		c := rune(candBytes[pos])
		dbg("|---> Current candidate: %q [%d] %c:%c", string(candBytes), i, c, b)
		if b == '?' || c == b {
			continue
		}

		if c == '?' {
			candBytes[pos] = byte(b)
			continue
		}

		return false

	}
	dbg("|---> FOUND: %q", string(candBytes))

	return true
}

func solve2(s []string) int {
	res := 0
	dbg("========== PART 2 ===========")
	res = shortestSequence(strings.Join(s, ""))

	return res
}
