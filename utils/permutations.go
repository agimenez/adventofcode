package utils

import "iter"

// NOTE: AI generated

// Permutations returns an iterator over all permutations of the input slice.
// Uses Heap's algorithm for efficient generation.
// Each yielded slice is a new copy, safe to store or modify.
func Permutations[T any](s []T) iter.Seq[[]T] {
	return func(yield func([]T) bool) {
		if len(s) == 0 {
			return
		}

		// Work on a copy to avoid modifying the original
		arr := make([]T, len(s))
		copy(arr, s)

		// Heap's algorithm using an explicit stack instead of recursion
		n := len(arr)
		c := make([]int, n) // control array

		// Yield the first permutation
		tmp := make([]T, n)
		copy(tmp, arr)
		if !yield(tmp) {
			return
		}

		i := 0
		for i < n {
			if c[i] < i {
				if i%2 == 0 {
					arr[0], arr[i] = arr[i], arr[0]
				} else {
					arr[c[i]], arr[i] = arr[i], arr[c[i]]
				}

				// Yield current permutation
				tmp := make([]T, n)
				copy(tmp, arr)
				if !yield(tmp) {
					return
				}

				c[i]++
				i = 0
			} else {
				c[i] = 0
				i++
			}
		}
	}
}

// PermutationsIndexed returns an iterator over all permutations with their index.
// Index starts at 0 and increments for each permutation.
func PermutationsIndexed[T any](s []T) iter.Seq2[int, []T] {
	return func(yield func(int, []T) bool) {
		idx := 0
		for perm := range Permutations(s) {
			if !yield(idx, perm) {
				return
			}
			idx++
		}
	}
}

// PermutationsInPlace returns an iterator that yields permutations without copying.
// WARNING: The yielded slice is reused between iterations - do not store it directly.
// Use this for better performance when you only need to read each permutation once.
func PermutationsInPlace[T any](s []T) iter.Seq[[]T] {
	return func(yield func([]T) bool) {
		if len(s) == 0 {
			return
		}

		// Work on a copy to avoid modifying the original
		arr := make([]T, len(s))
		copy(arr, s)

		n := len(arr)
		c := make([]int, n)

		// Yield the first permutation
		if !yield(arr) {
			return
		}

		i := 0
		for i < n {
			if c[i] < i {
				if i%2 == 0 {
					arr[0], arr[i] = arr[i], arr[0]
				} else {
					arr[c[i]], arr[i] = arr[i], arr[c[i]]
				}

				if !yield(arr) {
					return
				}

				c[i]++
				i = 0
			} else {
				c[i] = 0
				i++
			}
		}
	}
}

// CountPermutations returns the number of permutations for a slice of length n.
// This is n! (factorial).
func CountPermutations(n int) int {
	if n <= 1 {
		return 1
	}
	result := 1
	for i := 2; i <= n; i++ {
		result *= i
	}
	return result
}

// CollectPermutations collects all permutations into a slice.
// Convenience function when you need all permutations in memory.
func CollectPermutations[T any](s []T) [][]T {
	result := make([][]T, 0, CountPermutations(len(s)))
	for perm := range Permutations(s) {
		result = append(result, perm)
	}
	return result
}

// PermutationsWithRepetition returns an iterator over all sequences of k
// elements from s, where each element can be picked more than once and order
// matters (the Cartesian power of s). For s = [a b] and k = 2 it yields
// [a a], [a b], [b a] and [b b].
//
// Sequences are generated in lexicographic order of their indices in s.
// Each yielded slice is a new copy, safe to store or modify.
//
// k can be larger than len(s).
// If k < 0, or s is empty and k > 0, no sequences are yielded.
// If k == 0, yields one empty slice.
func PermutationsWithRepetition[T any](s []T, k int) iter.Seq[[]T] {
	return func(yield func([]T) bool) {
		n := len(s)

		if k < 0 || (n == 0 && k > 0) {
			return
		}
		if k == 0 {
			yield([]T{})
			return
		}

		// The indices count in base n, like an odometer.
		indices := make([]int, k)

		for {
			seq := make([]T, k)
			for i, idx := range indices {
				seq[i] = s[idx]
			}
			if !yield(seq) {
				return
			}

			// Increment the rightmost index, and carry to the left when it
			// wraps around.
			i := k - 1
			for i >= 0 && indices[i] == n-1 {
				indices[i] = 0
				i--
			}
			if i < 0 {
				return
			}
			indices[i]++
		}
	}
}

// CountPermutationsWithRepetition returns the number of sequences that
// [PermutationsWithRepetition] yields: n^k.
// Returns 0 for invalid inputs (k < 0, or n == 0 and k > 0).
// The result overflows for large n and k.
func CountPermutationsWithRepetition(n, k int) int {
	if k < 0 || n < 0 || (n == 0 && k > 0) {
		return 0
	}

	result := 1
	for range k {
		result *= n
	}
	return result
}

// CollectPermutationsWithRepetition collects all sequences from
// [PermutationsWithRepetition] into a slice.
func CollectPermutationsWithRepetition[T any](s []T, k int) [][]T {
	result := make([][]T, 0, CountPermutationsWithRepetition(len(s), k))
	for seq := range PermutationsWithRepetition(s, k) {
		result = append(result, seq)
	}
	return result
}
