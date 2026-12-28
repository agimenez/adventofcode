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

	m := parseMachine(s)
	dbg("%+v", m)
	res = m.Run()

	dbg("")
	return res
}

type machine struct {
	state rune
	steps int

	rules map[rune][2]rule

	tape map[int]int
}

func (m machine) Run() int {
	m.tape = map[int]int{}

	tape := NewTape()

	// res := 0
	for cursor := 0; m.steps > 0; m.steps-- {
		v := tape.Get(cursor)
		rule := m.rules[m.state][v]

		tape.Set(cursor, rule.val)
		cursor += rule.offset
		m.state = rule.next
	}

	return Reduce(tape.Values(), 0, ReduceSum)
	// return res
}

type tape struct {
	left  []int
	right []int
}

func NewTape() tape {
	return tape{
		left:  make([]int, 0),
		right: make([]int, 0),
	}
}

// Order doesn't matter, just want the values
func (t tape) Values() []int {
	return slices.Concat(t.left, t.right)
}

func (t tape) Get(pos int) int {
	s := t.right
	if pos < 0 {
		s = t.left
		pos = -pos - 1
	}

	if pos >= len(s) {
		return 0
	}

	return s[pos]
}

func (t *tape) Set(pos int, v int) {
	s := &t.right
	if pos < 0 {
		s = &t.left
		pos = -pos - 1
	}

	if pos >= len(*s) {
		*s = append(*s, 0)
	}

	(*s)[pos] = v

}

type rule struct {
	val    int
	offset int
	next   rune
}

func parseMachine(s []string) machine {
	m := machine{rules: map[rune][2]rule{}}

	fmt.Sscanf(s[0], "Begin in state %c.", &m.state)
	fmt.Sscanf(s[1], "Perform a diagnostic checksum after %d steps.", &m.steps)
	for i := 2; i < len(s); {
		// Skip blank lines
		if s[i] == "" {
			i++
			continue
		}

		var state rune
		fmt.Sscanf(s[i], "In state %c:", &state)
		i++
		m.rules[state], i = readState(s, i)
	}

	return m
}

func readState(s []string, i int) ([2]rule, int) {
	var r [2]rule
	dbg("ReadState: %q", s[i])
	r[0], i = readRule(s, i+1)
	r[1], i = readRule(s, i+1)

	return r, i

}

func readRule(s []string, i int) (rule, int) {
	dbg("|=> Rule: %q", s[i])
	r := rule{}
	fmt.Sscanf(s[i], "    - Write the value %d.", &r.val)
	i++
	var dir string
	fmt.Sscanf(s[i], "    - Move one slot to the %s", &dir)
	if dir == "right." { // sscanf will also include the dot
		r.offset = 1
	} else {
		r.offset = -1
	}
	i++
	fmt.Sscanf(s[i], "    - Continue with state %c", &r.next)

	return r, i + 1
}

func solve2(s []string) int {
	res := 0
	dbg("========== PART 2 ===========")

	return res
}
