package utils

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Range is an inclusive interval of integers, such as 3-7.
type Range struct {
	min, max int
}

// Min returns the first value in r.
func (r Range) Min() int {
	return r.min
}

// Max returns the last value in r.
func (r Range) Max() int {
	return r.max
}

// NewRange parses a range written as "min-max", such as "3-7".
// It does not support negative numbers, and it panics if in has no "-".
func NewRange(in string) Range {
	var r Range

	parts := strings.Split(in, "-")
	r.min, _ = strconv.Atoi(parts[0])
	r.max, _ = strconv.Atoi(parts[1])

	return r
}

// NewRangeFromInt creates a new range comprising [a,b].
// It will keep the right order
func NewRangeFromInt(a, b int) Range {
	var r Range

	r.min = min(a, b)
	r.max = max(a, b)

	return r
}

// Shift returns a range shifted by the offset value.
// [a, b] -> [a+offset, b+offset]
func (r Range) Shift(offset int) Range {
	return NewRangeFromInt(
		r.min+offset,
		r.max+offset,
	)
}

// SubtractFrom subtracts the range from a value.
// [a, b] -> [n-b, n-a]
// Note that this causes the two ends to end up flipped
func (r Range) SubtractFrom(n int) Range {
	return NewRangeFromInt(n-r.max, n-r.min)
}

// KeepBelowIncluding returns the bottom part of a range up to n.
// Returns false if the ending range is empty (n < min)
func (r Range) KeepBelowIncluding(n int) (Range, bool) {
	if r.min > n {
		return Range{}, false
	}

	return NewRangeFromInt(r.min, min(r.max, n)), true
}

// KeepAboveIncluding returns the top part of a range from n.
// Returns false if the resulting range is empty (n > max)
func (r Range) KeepAboveIncluding(n int) (Range, bool) {
	if r.max < n {
		return Range{}, false
	}

	return NewRangeFromInt(max(r.min, n), r.max), true
}

// String formats r as "min-max".
func (r Range) String() string {
	return fmt.Sprintf("%d-%d", r.min, r.max)
}

// Contains reports whether r2 is fully inside r.
func (r Range) Contains(r2 Range) bool {
	return r.min <= r2.min && r.max >= r2.max
}

// Overlaps reports whether r2 starts inside r.
// It is not symmetric: it expects r to start at or before r2, as in a sorted
// list of ranges.
func (r Range) Overlaps(r2 Range) bool {
	return r.min <= r2.min && r.max >= r2.min
}

// IsContiguousTo reports whether r starts right after r2 ends, with no gap
// and no overlap. For example, 16-25 is contiguous to 10-15.
func (r Range) IsContiguousTo(r2 Range) bool {
	return r.min == r2.max+1
}

// Merge returns the smallest range that holds both r and r2.
// If there is a gap between them, the result includes the gap.
func (r Range) Merge(r2 Range) Range {
	return Range{
		min: Min(r.min, r2.min),
		max: Max(r.max, r2.max),
	}
}

// MergeContiguous merges r2 into r if they overlap or if r2 starts right
// after r ends. It then returns the merged range and true. Otherwise it
// returns r unchanged and false.
//
// Like [Range.Overlaps], it expects r to start at or before r2.
func (r Range) MergeContiguous(r2 Range) (Range, bool) {
	if r.Overlaps(r2) || r2.IsContiguousTo(r) {
		return r.Merge(r2), true
	}

	return r, false
}

// ContainsInt reports whether v is in r.
func (r Range) ContainsInt(v int) bool {
	if r.min <= v && v <= r.max {
		return true
	}

	return false
}

// Cmp compares r and r2 by their first value. Use it with slices.SortFunc.
func (r Range) Cmp(r2 Range) int {
	return cmp.Compare(r.min, r2.min)
}

// NumValues returns how many integers r holds.
func (r Range) NumValues() int {
	return r.max - r.min + 1
}

// ToSlice returns all the integers in r, in increasing order.
func (r Range) ToSlice() []int {

	result := make([]int, r.max-r.min+1)
	for i := range result {
		result[i] = r.min + i
	}

	return result
}

// All returns an iterator that yields (value, true) for each integer in the range.
func (r Range) All(yield func(int, bool) bool) {
	for i := r.min; i <= r.max; i++ {
		if !yield(i, true) {
			return
		}
	}
}

// MergeRanges returns the ranges in rs sorted by their first value, with
// overlapping or touching ranges joined into one. For example, 5-6, 1-2 and
// 3-4 give 1-6, and 1-5 and 3-8 give 1-8.
//
// rs is not modified. An empty or nil rs gives an empty, non-nil slice.
func MergeRanges(rs []Range) []Range {
	sorted := slices.Clone(rs)
	slices.SortFunc(sorted, Range.Cmp)

	res := make([]Range, 0, len(sorted))
	for _, r := range sorted {
		if n := len(res); n > 0 {
			if merged, ok := res[n-1].MergeContiguous(r); ok {
				res[n-1] = merged
				continue
			}
		}
		res = append(res, r)
	}

	return res
}
