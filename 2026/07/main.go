package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"os"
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

func solve(lines []string) (Point, Point, time.Duration, time.Duration) {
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

// This one is similar to 2015/07
func solve1(s []string) Point {
	backup := NewBackup()

	for _, l := range s {
		backup.AddInstruction(l)
	}

	dbg("%v", backup)

	res, _ := backup.Resolve("SHOVEL")
	return res
}

type resolveFunc func() Point

// Instructions can be repeated, and not all elements are directly resolvable
// One way is to treat them as a system of linear equations, and other is to use kind of
// propagation: try to resolve in passes the nodes that can be resolved until nothing else can be
// reslved.
type rule struct {
	kind     string   // "at", "between", "from"
	operands []string // The operands, depending on "kind"
	point    Point    // Coordinates ("at") or offset ("from")
	raw      string
}

type backup struct {
	known map[string]Point
	rules []rule
}

func NewBackup() backup {
	backup := backup{
		known: map[string]Point{},
		rules: []rule{},
	}
	return backup
}

func (b backup) Resolve(loc string) (Point, map[string][]string) {
	dbg("Resolve %q", loc)
	if v, ok := b.known[loc]; ok {
		dbg("BLAH")
		return v, nil
	}

	unknowns := map[string][]string{}
	progress := true
	for progress {
		progress = false
		for _, rule := range b.rules {
			u, changed := b.trySolve(rule)
			if changed {
				progress = true
			}

			if len(u) > 0 {
				unknowns[rule.raw] = u
			} else {
				delete(unknowns, rule.raw)
			}
		}

	}

	if v, ok := b.known[loc]; ok {
		return v, nil
	}

	return P0, unknowns
}

func (b backup) trySolve(rule rule) ([]string, bool) {
	unknowns := []string{}
	progress := false
	dbg("| => Processing %q", rule.raw)
	switch rule.kind {
	case "from":
		// A is x,y from B
		// => A = B + offset
		// => B = A - offset

		valA, knownA := b.known[rule.operands[0]]
		if !knownA {
			unknowns = append(unknowns, rule.operands[0])
		}

		valB, knownB := b.known[rule.operands[1]]
		if !knownB {
			unknowns = append(unknowns, rule.operands[1])
		}

		// => A = B + offset
		if !knownA && knownB {
			b.known[rule.operands[0]] = valB.Sum(rule.point)
			progress = true
		}

		// => B = A - offset
		if !knownB && knownA {
			b.known[rule.operands[1]] = valA.Sub(rule.point)
			progress = true
		}

	case "between":
		// A is between B and C
		// => A = (B + C) / 2
		// => B = 2A - C
		// => C = 2A - B

		valA, knownA := b.known[rule.operands[0]]
		if !knownA {
			unknowns = append(unknowns, rule.operands[0])
		}

		valB, knownB := b.known[rule.operands[1]]
		if !knownB {
			unknowns = append(unknowns, rule.operands[1])
		}

		valC, knownC := b.known[rule.operands[2]]
		if !knownC {
			unknowns = append(unknowns, rule.operands[2])
		}

		// => A = (B + C) / 2
		if !knownA && knownB && knownC {
			b.known[rule.operands[0]] = valB.Sum(valC).Div(2)
			progress = true
		}

		// => B = 2A - C
		if !knownB && knownA && knownC {
			b.known[rule.operands[1]] = valA.Mul(2).Sub(valC)
			progress = true
		}

		// => C = 2A - B
		if !knownC && knownA && knownB {
			b.known[rule.operands[2]] = valA.Mul(2).Sub(valB)
			progress = true
		}
	}

	return unknowns, progress
}

func (b *backup) AddInstruction(l string) {
	parts := strings.Fields(l)
	dest := parts[0]

	dbg("Inserting %q: %v", dest, l)
	var r rule
	r.raw = l

	// A is at x,y
	if parts[2] == "at" {
		r.kind = parts[2]
		r.point = NewPointFromStr(parts[3])
		b.known[dest] = r.point
	} else if parts[3] == "from" { // A is x,y from B
		r.kind = parts[3]
		r.point = NewPointFromStr(parts[2])
		r.operands = []string{parts[0], parts[4]}
	} else if parts[2] == "between" { // A is between B and C
		r.kind = parts[2]
		r.operands = []string{parts[0], parts[3], parts[5]}
	} else {
		// <o> PANIK
		panic("Unknown instruction: " + l)
	}

	b.rules = append(b.rules, r)

}

func solve2(s []string) Point {
	dbg("========== PART 2 ===========")

	backup := NewBackup()

	for _, l := range s {
		backup.AddInstruction(l)
	}

	res, unknowns := backup.Resolve("X")

	if unknowns != nil {
		// We have unsolved rules with unknown entries. From these, search the ones relevant to X
		names, rules := bfs(unknowns, "X")

		var err error
		res, err = backup.SolveLinear(names, rules, "X")
		if err != nil {
			fmt.Printf("ERROR: %s\n", err)
		}
	}

	return res
}

func bfs(unknowns map[string][]string, start string) (Set[string], Set[string]) {
	// Invert unknowns: for each unknown location, the stuck rules it appears in
	byName := map[string][]string{}
	for raw, names := range unknowns {
		for _, name := range names {
			byName[name] = append(byName[name], raw)
		}
	}

	seenNames := NewSet[string]()
	seenNames.Add(start)
	seenRules := NewSet[string]()
	queue := []string{start}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		for _, raw := range byName[cur] {
			if !seenRules.Add(raw) {
				continue
			}

			// Only unknown names are in unknowns[raw], so known locations never link rules
			for _, next := range unknowns[raw] {
				if seenNames.Add(next) {
					queue = append(queue, next)
				}
			}
		}
	}

	fmt.Printf("Connected to %q: %d rules, %d unknown locations\n", start, seenRules.Len(), seenNames.Len())
	for raw := range seenRules.All() {
		dbg("  %s (unknown: %v)", raw, unknowns[raw])
	}

	return seenNames, seenRules
}

// SolveLinear builds a system of linear equations from the given rules, one column per unknown
// location in names, and solves it with Gaussian elimination. x and y never mix, so the matrix has
// two right-hand side columns, one for each.
//
//	A is dx,dy from B    => A - B = offset
//	A is between B and C => 2A - B - C = 0
//
// Known locations are moved to the right-hand side.
func (b backup) SolveLinear(names, rules Set[string], target string) (Point, error) {
	// Columns: target first, so it's easy to find after the reduction
	cols := map[string]int{target: 0}
	for name := range names.All() {
		if _, ok := cols[name]; !ok {
			cols[name] = len(cols)
		}
	}
	numCols := len(cols)

	byRaw := map[string]rule{}
	for _, r := range b.rules {
		byRaw[r.raw] = r
	}

	type term struct {
		name string
		coef int
	}

	// Rows: one per rule. [0..numCols-1] coefficients, [numCols] x side, [numCols+1] y side
	aug := [][]float64{}
	for raw := range rules.All() {
		r := byRaw[raw]

		var terms []term
		rhs := P0
		switch r.kind {
		case "from":
			terms = []term{{r.operands[0], 1}, {r.operands[1], -1}}
			rhs = r.point
		case "between":
			terms = []term{{r.operands[0], 2}, {r.operands[1], -1}, {r.operands[2], -1}}
		}

		row := make([]float64, numCols+2)
		for _, t := range terms {
			if v, ok := b.known[t.name]; ok {
				rhs = rhs.Sub(v.Mul(t.coef))
				continue
			}

			row[cols[t.name]] += float64(t.coef)
		}
		row[numCols] = float64(rhs.X)
		row[numCols+1] = float64(rhs.Y)

		aug = append(aug, row)
	}
	dbg("Matrix: %d rows x %d columns", len(aug), numCols)

	pivotCols, freeCols := rref(aug, numCols)
	dbg("Pivots: %d, free: %d", len(pivotCols), len(freeCols))

	// The target is column 0, so if it has a pivot, it's in row 0
	if len(pivotCols) == 0 || pivotCols[0] != 0 {
		return P0, fmt.Errorf("%s is a free variable", target)
	}

	for _, f := range freeCols {
		if math.Abs(aug[0][f]) > tolerance {
			return P0, fmt.Errorf("%s depends on free variable %d", target, f)
		}
	}

	dbg("%s before rounding: (%v,%v)", target, aug[0][numCols], aug[0][numCols+1])

	return NewPoint(int(math.Round(aug[0][numCols])), int(math.Round(aug[0][numCols+1]))), nil
}

const tolerance = 1e-6

// rref reduces aug to reduced row echelon form, in place, with Gaussian elimination and partial
// pivoting. The first numCols columns are coefficients; the rest are right-hand sides. It returns
// the pivot columns (pivotCols[i] is the pivot of row i) and the free columns.
// From 2025/10.
func rref(aug [][]float64, numCols int) ([]int, []int) {
	numRows := len(aug)
	pivotCols := []int{}
	pivotRow := 0

	for col := 0; col < numCols && pivotRow < numRows; col++ {
		// Find pivot (largest absolute value in this column)
		maxRow := pivotRow
		for row := pivotRow + 1; row < numRows; row++ {
			if math.Abs(aug[row][col]) > math.Abs(aug[maxRow][col]) {
				maxRow = row
			}
		}

		if math.Abs(aug[maxRow][col]) < tolerance {
			continue // no pivot in this column, it's a free variable
		}

		aug[pivotRow], aug[maxRow] = aug[maxRow], aug[pivotRow]

		// Scale pivot row to make pivot = 1
		scale := aug[pivotRow][col]
		for j := col; j < len(aug[pivotRow]); j++ {
			aug[pivotRow][j] /= scale
		}

		// Eliminate all other rows (both above and below for RREF)
		for row := range numRows {
			if row != pivotRow && math.Abs(aug[row][col]) > tolerance {
				factor := aug[row][col]
				for j := col; j < len(aug[row]); j++ {
					aug[row][j] -= factor * aug[pivotRow][j]
				}
			}
		}

		pivotCols = append(pivotCols, col)
		pivotRow++
	}

	pivotSet := NewSet[int]()
	for _, p := range pivotCols {
		pivotSet.Add(p)
	}
	freeCols := []int{}
	for col := range numCols {
		if !pivotSet.Contains(col) {
			freeCols = append(freeCols, col)
		}
	}

	return pivotCols, freeCols
}
