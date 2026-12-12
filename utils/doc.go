// Package utils holds the helpers shared by the Advent of Code solutions in
// this repository.
//
// It covers the things most puzzles end up needing:
//
//   - Debug output controlled by the -debug-level flag (see [Debug] and [Dbg]).
//   - 2D coordinates with [Point], and character maps with [Grid].
//   - Inclusive integer intervals with [Range].
//   - Small integer helpers such as [Mod], [Abs], [GCD] and [LCM].
//   - Input parsing helpers such as [ToInt], [LinesToIntSlice] and
//     [CSVToIntSlice].
//   - A generic [Reduce].
//   - A generic min-heap, [PriorityQueue], for Dijkstra and A* searches.
//   - Iterators over combinations and permutations of a slice
//     (see [Combinations] and [Permutations]).
//   - Iterators that can pick the same element more than once:
//     [CombinationsWithRepetition] when order does not matter, and
//     [PermutationsWithRepetition] when it does.
//
// These four iterators each have a Count function that returns how many
// slices it yields, and a Collect function that returns them all in one
// slice, for example [CountPermutationsWithRepetition] and
// [CollectPermutationsWithRepetition].
//
// Coordinates use screen orientation: X grows to the right and Y grows
// downwards, so the first line of the puzzle input is at Y == 0.
//
// Parsing helpers ignore conversion errors and use zero instead. Puzzle
// input is well formed, so this keeps the calling code short.
package utils
