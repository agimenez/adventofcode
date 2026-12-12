package utils_test

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/agimenez/adventofcode/utils"
)

func TestPriorityQueue_Order(t *testing.T) {
	tests := []struct {
		name string
		in   []int
	}{
		{"empty", nil},
		{"one", []int{7}},
		{"sorted", []int{1, 2, 3, 4, 5}},
		{"reversed", []int{5, 4, 3, 2, 1}},
		{"duplicates", []int{3, 1, 3, 2, 1, 2}},
		{"negatives", []int{0, -5, 10, -1, 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pq := utils.NewPriorityQueue(func(a, b int) bool { return a < b })
			for _, v := range tt.in {
				pq.Push(v)
			}

			if pq.Len() != len(tt.in) {
				t.Fatalf("Len() = %d, want %d", pq.Len(), len(tt.in))
			}

			got := []int{}
			for pq.Len() > 0 {
				got = append(got, pq.Pop())
			}

			want := slices.Clone(tt.in)
			slices.Sort(want)
			if want == nil {
				want = []int{}
			}
			if !slices.Equal(got, want) {
				t.Errorf("pop order = %v, want %v", got, want)
			}
		})
	}
}

func TestPriorityQueue_MaxHeap(t *testing.T) {
	pq := utils.NewPriorityQueue(func(a, b int) bool { return a > b })
	for _, v := range []int{2, 9, 4} {
		pq.Push(v)
	}

	for _, want := range []int{9, 4, 2} {
		if got := pq.Pop(); got != want {
			t.Errorf("Pop() = %d, want %d", got, want)
		}
	}
}

func TestPriorityQueue_Struct(t *testing.T) {
	type state struct {
		name string
		cost int
	}

	pq := utils.NewPriorityQueue(func(a, b state) bool { return a.cost < b.cost })
	pq.Push(state{"c", 30})
	pq.Push(state{"a", 10})
	pq.Push(state{"b", 20})

	if got := pq.Peek(); got.name != "a" {
		t.Errorf("Peek() = %v, want a", got)
	}
	if pq.Len() != 3 {
		t.Errorf("Peek() changed Len() to %d, want 3", pq.Len())
	}

	for _, want := range []string{"a", "b", "c"} {
		if got := pq.Pop(); got.name != want {
			t.Errorf("Pop() = %v, want %s", got, want)
		}
	}
}

// Mixes pushes and pops, as a search loop does, and checks every pop against
// the minimum of a plain slice.
func TestPriorityQueue_Interleaved(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	pq := utils.NewPriorityQueue(func(a, b int) bool { return a < b })
	ref := []int{}

	for i := 0; i < 10000; i++ {
		if len(ref) == 0 || r.IntN(3) > 0 {
			v := r.IntN(1000)
			pq.Push(v)
			ref = append(ref, v)
			continue
		}

		got := pq.Pop()
		m := slices.Min(ref)
		ref = slices.Delete(ref, slices.Index(ref, m), slices.Index(ref, m)+1)
		if got != m {
			t.Fatalf("step %d: Pop() = %d, want %d", i, got, m)
		}
	}

	if pq.Len() != len(ref) {
		t.Errorf("Len() = %d, want %d", pq.Len(), len(ref))
	}
}

func TestPriorityQueue_PopEmptyPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Pop() on an empty queue did not panic")
		}
	}()

	pq := utils.NewPriorityQueue(func(a, b int) bool { return a < b })
	pq.Pop()
}
