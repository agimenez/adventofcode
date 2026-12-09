package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"slices"
	"sort"
	"strings"
	"time"

	. "github.com/agimenez/adventofcode/utils"
)

var (
	debug  bool
	binary bool
)

func dbg(f string, v ...any) {
	if debug {
		fmt.Printf(f+"\n", v...)
	}
}

func init() {
	flag.BoolVar(&debug, "debug", false, "enable debug")
	flag.BoolVar(&binary, "binary", false, "part 2: find the step with binary search instead of the triangular root")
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
	dbg("========== PART 2 ===========")

	pass := parseInput(s)
	pass.start += 100000000000000

	var p strings.Builder
	now := time.Now()
	for pos := pass.start; pos < pass.start+pass.length; pos++ {
		p.WriteRune(findInSeed(pass, pos))

	}
	dur1 := time.Since(now)
	now = time.Now()
	for pos := pass.start; pos < pass.start+pass.length; pos++ {
		p.WriteRune(findInSeedBinary(pass, pos))

	}
	dur2 := time.Since(now)

	fmt.Printf("Part 2: %q\n", p.String())
	fmt.Printf("Triangular: %v\nBinary: %v\n", dur1, dur2)

	return 0
}

func findInSeed(pass pass, pos int) rune {
	// This is a triangular number problem, where after a seed "abcde", we add the triangular
	// sequence number of characters
	// abcde1223334444[...]
	// So, for each step N we can use T(n) = (n(n+1))/2 to derive the range, given L the initial
	// length of the seed: [L+T(n-1)+1 .. L+T(n)]
	// We can use the Triangular root[1] to derive the step this position was generated from.
	// If we keep calculating triangular roots until p <= L, then we get the original character the
	// position was copied from.
	//
	// Example: (seed "abcde", L=5, p=10)
	// abcdeacbedc
	//          ^
	// Given x = p-L:
	// n = (sqrt(8x+1)-1)/2
	// n = (sqrt(41)-1)/2
	// n = (~6.4-1)/2
	// n = 2.7 => Rounding up => N = 3.
	// Using the range formula, we know the destination block range is [9..11].
	// To get the position within the source range:
	// Consider k = the offset within the current block [k = p - (L+T(N-1)+1)] (k=1)
	// To get the position in the source range (which is [N .. 2N-1]) => psrc = 2N-1-k = 4
	// Since 4 <= L, then we get it from the seed. Otherwise, we'd need to keep finding the
	// triangular root of that other result:
	// abcdeacbedc
	//    ^     ^
	//   src  dst
	//
	// [1] https://en.wikipedia.org/wiki/Triangular_number#Triangular_roots_and_tests_for_triangular_numbers

	T := func(n int) int {
		return (n * (n + 1)) / 2
	}

	L := len(pass.seed)

	for pos > L {
		x := pos - L
		n := (math.Sqrt(float64(8.0*x+1)) - 1) / 2
		dbg("== POS: %d", pos)
		nInt := int(math.Ceil(n))
		dbg("| => got N = %f (%d)", n, nInt)

		k := pos - (L + T(nInt-1) + 1)
		dbg("| => Offset (k=%d) ", k)
		dbg("| => L = %d, T(n-1) = T(%d) = %d + 1 = %d", L, nInt-1, T(nInt-1), L+T(nInt-1)+1)

		psrc := 2*nInt - 1 - k
		dbg("| => psrc = %d", psrc)
		dbg("| ===> NEXT")

		pos = psrc

	}

	dbg("| => Orig (psrc): %d (%c)", pos, pass.seed[pos-1])
	return rune(pass.seed[pos-1])
}

// findInSeedBinary is findInSeed, but it finds the step with a binary search over N instead of
// the triangular root, so it uses integers only.
func findInSeedBinary(pass pass, pos int) rune {
	T := func(n int) int {
		return (n * (n + 1)) / 2
	}

	L := len(pass.seed)

	for pos > L {
		dbg("== POS: %d", pos)

		// Smallest N with L + T(N) >= pos. The upper bound keeps T from overflowing.
		nInt := sort.Search(3_000_000_000, func(n int) bool {
			return L+T(n) >= pos
		})
		dbg("| => got N = %d", nInt)

		k := pos - (L + T(nInt-1) + 1)
		dbg("| => Offset (k=%d) ", k)

		psrc := 2*nInt - 1 - k
		dbg("| => psrc = %d", psrc)

		pos = psrc
	}

	dbg("| => Orig (psrc): %d (%c)", pos, pass.seed[pos-1])
	return rune(pass.seed[pos-1])
}
