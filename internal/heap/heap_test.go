package heap

import (
	"github.com/rinatkh/classroom9/internal/testutil"
	"math/rand"
	"slices"
	"testing"
)

func invariant(t *testing.T, h *Min) {
	t.Helper()
	for child := 1; child < h.Len(); child++ {
		if h.values[(child-1)/2] > h.values[child] {
			t.Fatalf("heap broken: %v", h.values)
		}
	}
}
func TestHeapLifecycle(t *testing.T) {
	for _, tc := range testutil.Cases() {
		t.Run(tc.Name, func(t *testing.T) {
			input := slices.Clone(tc.Values)
			original := slices.Clone(input)
			h := New(input)
			if h.Len() != len(input) {
				t.Fatal("Len")
			}
			invariant(t, h)
			snapshot := h.Values()
			if len(snapshot) > 0 {
				snapshot[0] = 12345
				if h.values[0] == 12345 {
					t.Fatal("snapshot aliases heap")
				}
			}
			if len(input) > 0 {
				input[0] = 123456
				if h.values[0] == 123456 {
					t.Fatal("New aliases input")
				}
			}
			want := slices.Clone(original)
			want = append(want, -17)
			slices.Sort(want)
			h.Push(-17)
			invariant(t, h)
			for i, v := range want {
				before := h.Len()
				got, ok := h.Peek()
				if !ok || got != v || h.Len() != before {
					t.Fatalf("Peek %d: %d %v want %d", i, got, ok, v)
				}
				got, ok = h.Pop()
				if !ok || got != v || h.Len() != before-1 {
					t.Fatalf("Pop %d: %d %v", i, got, ok)
				}
				invariant(t, h)
			}
			if v, ok := h.Pop(); ok || v != 0 {
				t.Fatal("empty Pop")
			}
			if v, ok := h.Peek(); ok || v != 0 {
				t.Fatal("empty Peek")
			}
		})
	}
}
func TestZeroAndInterleaved(t *testing.T) {
	for seed := int64(0); seed < 12; seed++ {
		t.Run(string(rune('A'+seed)), func(t *testing.T) {
			random := rand.New(rand.NewSource(seed))
			var h Min
			var model []int
			for step := 0; step < 500; step++ {
				if len(model) == 0 || random.Intn(3) > 0 {
					v := random.Intn(101) - 50
					h.Push(v)
					model = append(model, v)
				} else {
					slices.Sort(model)
					v, ok := h.Pop()
					if !ok || v != model[0] {
						t.Fatal("oracle")
					}
					model = model[1:]
				}
				invariant(t, &h)
				if h.Len() != len(model) {
					t.Fatal("length")
				}
				if len(model) > 0 {
					want := slices.Min(model)
					v, ok := h.Peek()
					if !ok || v != want {
						t.Fatal("minimum")
					}
				}
			}
		})
	}
}
