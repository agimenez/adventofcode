package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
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

	m := NewMicrowave(s[0])
	dbg("%v", m)

	nums := Set[int]{}
	for k := range 4 {
		for ops := range PermutationsWithRepetition(m.ops, k) {
			v := m.run(ops)
			if v > 0 {
				dbg("%d: %q", v, ops)
			}

			nums.Add(v)
		}
	}

	for k := range nums {
		res += k
	}

	dbg("")
	return res
}

func solve2(s []string) int {
	res := 0
	dbg("========== PART 2 ===========")
	m := NewMicrowave(s[0])
	// I knew the permutations complexity would bite me for part 2... back to good old BFS
	seen := NewSet[int]()
	queue := []int{0}
	seen.Add(0)

	var cur int
	for len(queue) > 0 {
		cur, queue = queue[0], queue[1:]

		for _, button := range m.ops {
			next := button.exec(cur)

			if next/10000 > 0 {
				continue
			}

			if !seen.Contains(next) {
				seen.Add(next)
				res += next

				queue = append(queue, next)
			}
		}
	}

	return res
}

type microwave struct {
	val int
	ops []Op
}

func (m microwave) run(ops []Op) int {
	v := 0
	for _, op := range ops {
		v = op.exec(v)
	}

	return v
}

type Op struct {
	name string
	exec func(val int) int
}

func (o Op) String() string {
	return o.name
}

func NewMicrowave(buttons string) microwave {
	m := microwave{
		ops: make([]Op, 0),
	}

	for button := range strings.FieldsSeq(buttons) {
		dbg("BUTTON: %q", button)

		m.ops = append(m.ops, parseButton(button))
	}

	return m
}

func parseButton(button string) Op {

	op := Op{name: button}
	value := button[1 : len(button)-1]
	dbg("|-> Value: %v", value)
	switch value[0] {
	case '*':
		param := ToInt(value[1:])
		op.exec = func(v int) int { return v * param }
		return op

	case '/':
		param := ToInt(value[1:])
		op.exec = func(v int) int { return v / param }
		return op

	case 'o':
		// I'm sure performance of this sucks, but it's only O(len input)
		op.exec = func(v int) int {
			s := strconv.FormatInt(int64(v), 8)
			return ToInt(s)
		}
		return op

	case 'b':
		op.exec = func(v int) int {
			return v / 10
		}
		return op

	default: // Can be [A] or [A->B]
		parts := strings.Split(value, "->")
		if len(parts) == 1 {
			op.exec = func(v int) int {
				return v*10 + ToInt(parts[0])
			}
			return op
		} else {
			op.exec = func(v int) int {
				s := strconv.Itoa(v)
				s = strings.ReplaceAll(s, parts[0], parts[1])

				return ToInt(s)

			}
			return op
		}
	}
}
