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

	pass := parseInput(s)
	var p strings.Builder
	p.WriteString(pass.seed)
	for step := 1; ; step++ {
		dbg("===== STEP %d =============", step)
		prev := p.String()

		start := step - 1
		end := 2*step - 1
		src := []rune(prev[start:end])
		dbg("| -> [%d:%d] => %q", step, step+step, src)
		slices.Reverse(src)
		p.WriteString(string(src))

		if p.Len() >= pass.start+pass.length {
			break
		}

	}

	fmt.Printf("Part 1: %q\n", p.String()[pass.start-1:pass.start+pass.length-1])

	dbg("")
	return res
}

type pass struct {
	seed          string
	start, length int
}

func parseInput(s []string) pass {
	p := pass{}

	p.seed = strings.Fields(s[0])[1]
	p.start = ToInt(strings.Fields(s[1])[2])
	p.length = ToInt(strings.Fields(s[2])[2])

	return p
}

func solve2(s []string) int {
	res := 0
	dbg("========== PART 2 ===========")

	return res
}
