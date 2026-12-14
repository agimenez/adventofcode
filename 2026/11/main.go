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
	res := 2026

	for _, l := range s {
		dbg("%v", l)
		ins := strings.Fields(l)
		if len(ins) > 5 && ins[5] == "if" {
			cmp := ins[7]
			cmpOp := ToInt(ins[8])
			switch cmp {
			case "<":
				if res >= cmpOp {
					continue
				}
			case ">":
				if res <= cmpOp {
					continue

				}
			}
		}

		// acc = acc + X
		if ins[2] == "acc" {
			res += ToInt(ins[4])
		} else {
			// acc = X - acc
			res = ToInt(ins[2]) - res

		}
	}

	dbg("")
	return res
}

func solve2(s []string) int {
	res := 0
	dbg("========== PART 2 ===========")

	ranges := []Range{NewRangeFromInt(2026, 2026)}
	for _, l := range slices.Backward(s) {
		dbg("%v", l)
		ins := strings.Fields(l)
		next := []Range{}
		dbg("|=> Ranges: %v", ranges)
		for _, r := range ranges {

			var newRange Range
			if ins[2] == "acc" {
				// acc = prev + (offset) => prev = acc - (offset)
				offset := ToInt(ins[4])
				newRange = r.Shift(-offset)

			} else {
				// acc = X - prev => prev = X - acc
				sub := ToInt(ins[2])
				newRange = r.SubtractFrom(sub)
			}

			if len(ins) > 5 && ins[5] == "if" {
				limit := ToInt(ins[8])
				cmpOp := ins[7]
				var ok bool
				switch cmpOp {
				case "<":

					// This is the part that did not run because of the if condition. In this case, we
					// need to take the ending range, and only filter out by the reverse of it
					// e.g for an AFTER range of 0-20, and a line:
					// acc = acc + 5 if acc < 10
					// Then we know that part of that resulting range comes from NOT evaluating that
					// (when acc was >=10). So (10-20) must come from BEFORE this line.
					r, ok = r.KeepAboveIncluding(limit)
					if ok {
						next = append(next, r)
					}

					// In this case, it's the normal run. We reverse the operation, but only for
					// those values that are below the limit
					newRange, ok = newRange.KeepBelowIncluding(limit - 1)

				case ">":
					// original part of the range that is skipped from execution of this line
					r, ok = r.KeepBelowIncluding(limit)
					if ok {
						next = append(next, r)
					}
					newRange, ok = newRange.KeepAboveIncluding(limit + 1)
				}

				if ok {
					next = append(next, newRange)
				}

			} else {
				// No if condition, just keep the part of the range
				next = append(next, newRange)
			}

		}
		ranges = MergeRanges(next)
		dbg("LEN: %d", len(ranges))
	}

	dbg("RES (%d): %v", len(ranges), ranges)
	for _, r := range ranges {
		res += r.NumValues()
	}

	return res
}
