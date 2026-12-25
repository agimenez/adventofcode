package utils

import (
	"flag"
	"fmt"
	"io"
	"iter"
	"log"
	"strconv"
	"strings"
)

var (
	// Debug is the current debug level. It is set from the -debug-level
	// command line flag, so it is only valid after flag.Parse runs.
	Debug int
)

func init() {
	flag.IntVar(&Debug, "debug-level", 0, "debug level")
}

// Dbg logs a message with [log.Printf] when [Debug] is at least level.
// It adds a newline at the end of the message.
func Dbg(level int, fmt string, v ...interface{}) {
	if Debug >= level {
		log.Printf(fmt+"\n", v...)
	}
}

// ParseInput reads all of r and returns its lines, without the newlines.
// A final newline does not produce an empty last line, so the result is the
// same whether or not the input ends with one.
//
// Use os.Stdin for the puzzle input, and strings.NewReader for a literal in
// tests:
//
//	lines := ParseInput(os.Stdin)
//	lines := ParseInput(strings.NewReader("1\n2\n3\n"))
//
// It panics if r returns an error.
func ParseInput(r io.Reader) []string {
	p, err := io.ReadAll(r)
	if err != nil {
		panic(fmt.Sprintf("could not read input: %v", err))
	}

	s := strings.TrimSuffix(string(p), "\n")
	if s == "" {
		return []string{}
	}

	return strings.Split(s, "\n")
}

// Point is a position or a direction on a 2D grid.
// Y grows downwards, so [Point.Up] decreases Y.
type Point struct {
	X, Y int
}

// P0 is the origin, (0,0).
var P0 = Point{0, 0}

// Commonly used Point helpers
var (
	PUp    = P0.Up()
	PRight = P0.Right()
	PDown  = P0.Down()
	PLeft  = P0.Left()
)

// PointOp is an operation we apply to a [Point], returning a modified point
type PointOp func(p Point) Point

// NewPoint returns the point (x,y).
func NewPoint(x, y int) Point {
	return Point{
		X: x,
		Y: y,
	}
}

// NewPointFromStr returns the point from string coordinates (literal "x,y").
func NewPointFromStr(c string) Point {
	p := strings.Split(c, ",")
	return NewPoint(ToInt(p[0]), ToInt(p[1]))
}

// Min returns the point with the smallest X and the smallest Y of p and p2.
// Use it with [Point.Max] to find the bounding box of a set of points.
func (p Point) Min(p2 Point) Point {
	return Point{
		X: Min(p.X, p2.X),
		Y: Min(p.Y, p2.Y),
	}
}

// Max returns the point with the largest X and the largest Y of p and p2.
func (p Point) Max(p2 Point) Point {
	return Point{
		X: Max(p.X, p2.X),
		Y: Max(p.Y, p2.Y),
	}
}

// String formats p as "(x,y)".
func (p Point) String() string {
	return fmt.Sprintf("(%d,%d)", p.X, p.Y)
}

// Up returns the point above p (Y - 1).
func (p Point) Up() Point {
	return Point{p.X, p.Y - 1}
}

// Down returns the point below p (Y + 1).
func (p Point) Down() Point {
	return Point{p.X, p.Y + 1}
}

// Left returns the point to the left of p (X - 1).
func (p Point) Left() Point {
	return Point{p.X - 1, p.Y}
}

// Right returns the point to the right of p (X + 1).
func (p Point) Right() Point {
	return Point{p.X + 1, p.Y}
}

// Sum returns p + p2. Use it to move a point by a direction.
func (p Point) Sum(p2 Point) Point {
	return Point{
		X: p.X + p2.X,
		Y: p.Y + p2.Y,
	}
}

// Neg returns -p, the opposite direction.
func (p Point) Neg() Point {
	return Point{
		X: -p.X,
		Y: -p.Y,
	}
}

// Sub returns p - p2.
func (p Point) Sub(p2 Point) Point {
	return p.Sum(p2.Neg())
}

// Div divides a vector by a scalar.
func (p Point) Div(s int) Point {
	p.X /= s
	p.Y /= s

	return p
}

// Mul multiplies a vector by a scalar.
func (p Point) Mul(s int) Point {
	p.X *= s
	p.Y *= s

	return p
}

// ManhattanDistance returns |p.X - p2.X| + |p.Y - p2.Y|.
func (p Point) ManhattanDistance(p2 Point) int {
	return Abs(p.X-p2.X) + Abs(p.Y-p2.Y)
}

// Rotate90CW rotates p 90 degrees clockwise around the origin, as seen on
// screen. For example, an up direction becomes a right direction.
func (p Point) Rotate90CW() Point {
	return Point{-p.Y, p.X}
}

// Rotate90CCW rotates p 90 degrees counterclockwise around the origin, as
// seen on screen. For example, an up direction becomes a left direction.
func (p Point) Rotate90CCW() Point {
	return Point{p.Y, -p.X}
}

// TurnRight is Rotate90CW: for a direction, it turns right.
func (p Point) TurnRight() Point { return p.Rotate90CW() }

// TurnLeft is Rotate90CCW: for a direction, it turns left.
func (p Point) TurnLeft() Point { return p.Rotate90CCW() }

// Transpose swaps X and Y. As seen on screen, it mirrors p across the diagonal
// that goes from the top-left to the bottom-right. Combined with the rotations,
// it gives the mirrored orientations of a grid.
func (p Point) Transpose() Point {
	return Point{p.Y, p.X}
}

// Orientations holds the 8 ways to turn or mirror a square grid around the
// origin, without changing distances between points. To turn or mirror a whole
// grid, apply the same function to each of its points. The first 4 are
// rotations; the last 4 are mirror images. As seen on screen (y grows down):
//
//	0 ( x,  y) identity
//	1 (-y,  x) rotate 90° clockwise
//	2 (-x, -y) rotate 180°
//	3 ( y, -x) rotate 90° counter-clockwise
//	4 ( y,  x) mirror across the \ diagonal
//	5 (-x,  y) mirror left-right
//	6 (-y, -x) mirror across the / diagonal
//	7 ( x, -y) mirror top-bottom
//
// The number in the table is the index in Orientations.
var Orientations = [8]func(Point) Point{
	func(p Point) Point { return p },
	Point.Rotate90CW,
	Point.Neg,
	Point.Rotate90CCW,
	Point.Transpose,
	func(p Point) Point { return Point{-p.X, p.Y} },
	func(p Point) Point { return Point{-p.Y, -p.X} },
	func(p Point) Point { return Point{p.X, -p.Y} },
}

// Adjacent returns an iterator over the neighbours of p, in the order up,
// right, down, left. If diagonals is true, it then yields the four diagonal
// neighbours: up-right, down-right, down-left, up-left.
//
// It does not check bounds. Use [Grid.AdjacentPoints] for that.
func (p Point) Adjacent(diagonals bool) iter.Seq[Point] {
	return func(yield func(p Point) bool) {
		dirs := []Point{
			p.Up(),
			p.Right(),
			p.Down(),
			p.Left(),
		}

		if diagonals {
			dirs = append(dirs, []Point{
				p.Up().Right(),
				p.Down().Right(),
				p.Down().Left(),
				p.Left().Up(),
			}...)
		}

		for _, p := range dirs {
			if !yield(p) {
				return
			}
		}
	}
}

// GetChInPoint returns the byte at p in s, where s is the puzzle input split
// in lines. The width is taken from the first line.
// If p is outside s, it returns ' ' and false.
func GetChInPoint(s []string, p Point) (byte, bool) {
	if p.Y > len(s)-1 || p.Y < 0 || p.X < 0 || p.X > len(s[0])-1 {
		return ' ', false
	}

	return s[p.Y][p.X], true
}

// Mod returns a modulo b. Unlike the % operator, the result is never
// negative when b is positive, which is what you want to wrap an index.
func Mod(a, b int) int {
	return (a%b + b) % b
}

// Min returns the smaller of a and b.
func Min(a, b int) int {
	if a < b {
		return a
	}

	return b
}

// Max returns the larger of a and b.
func Max(a, b int) int {
	if a > b {
		return a
	}

	return b
}

// Abs returns the absolute value of a.
func Abs(a int) int {
	if a < 0 {
		return -a
	}

	return a
}

// GCD returns the greatest common divisor of a and b.
func GCD(a, b int) int {
	if b == 0 {
		return a
	}
	return GCD(b, a%b)
}

// LCM returns the least common multiple of a and b.
// It multiplies a and b before it divides, so it can overflow for large values.
func LCM(a, b int) int {
	return a * b / GCD(a, b)
}

// SliceLCM returns the least common multiple of all the numbers.
// It panics if numbers is empty.
func SliceLCM(numbers []int) int {
	result := numbers[0]
	for i := 1; i < len(numbers); i++ {
		result = LCM(result, numbers[i])
	}
	return result
}

// ToInt converts s to an int. It returns 0 if s is not a valid number.
func ToInt(s string) int {
	v, _ := strconv.Atoi(s)

	return v
}

// LinesToIntSlice converts each line in s to an int with [ToInt].
func LinesToIntSlice(s []string) []int {
	res := []int{}
	for _, line := range s {
		res = append(res, ToInt(line))
	}

	return res
}

// CSVToIntSlice splits s on sep and converts each part to an int.
// Parts that are not valid numbers become 0.
func CSVToIntSlice(s string, sep string) []int {
	res := []int{}
	for _, p := range strings.Split(s, sep) {
		n, _ := strconv.Atoi(p)
		res = append(res, n)
	}

	return res
}

// ReduceFunc combines the accumulator with the next element and returns the
// new accumulator. See [Reduce].
type ReduceFunc[T, R any] func(R, T) R

// ReduceSum is a [ReduceFunc] that adds the elements. Use 0 as the initial value.
var ReduceSum = func(acc, n int) int {
	return acc + n
}

// ReduceMult is a [ReduceFunc] that multiplies the elements. Use 1 as the
// initial value.
var ReduceMult = func(acc, n int) int {
	return acc * n
}

// Reduce calls fn on each element of s in order, starting with init as the
// accumulator, and returns the final accumulator.
//
//	sum := Reduce(nums, 0, ReduceSum)
func Reduce[T, R any](s []T, init R, fn ReduceFunc[T, R]) R {
	res := init
	for i := range s {
		res = fn(res, s[i])
	}

	return res
}

func ReduceCollect[T, R any](seq iter.Seq[T], init R, fn ReduceFunc[T, R]) R {
	res := init
	for i := range seq {
		res = fn(res, i)
	}

	return res
}

type FilterFunc[T any] func(T) bool

func Filter[T any](s []T, fn FilterFunc[T]) []T {
	res := []T{}
	for _, elem := range s {
		if fn(elem) {
			res = append(res, elem)
		}
	}

	return res
}
