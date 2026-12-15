package heap

import (
	"slices"
	"testing"
)

func TestTopK(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	cases := []struct {
		name   string
		values []int
		k      int
	}{
		{"nil-zero", nil, 0}, {"empty-zero", []int{}, 0},
		{"nil-positive-invalid", nil, 1}, {"negative-k", []int{3, 1}, -1},
		{"too-large-k", []int{1, 2}, 3}, {"one", []int{7}, 1},
		{"zero-selection", []int{3, 1, 2}, 0}, {"max-only", []int{1, 9, 4}, 1},
		{"all-selected", []int{3, 1, 2}, 3}, {"already-sorted", []int{1, 2, 3, 4}, 2},
		{"reverse", []int{4, 3, 2, 1}, 2}, {"equal", []int{5, 5, 5}, 2},
		{"duplicates-count", []int{5, 1, 5, 3, 5}, 3}, {"negative", []int{-4, -1, -9}, 2},
		{"mixed", []int{0, -3, 8, -3, 4}, 4}, {"extremes", []int{-maxInt - 1, maxInt, 0}, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := slices.Clone(tc.values)
			got, ok := TopK(tc.values, tc.k)
			valid := tc.k >= 0 && tc.k <= len(tc.values)
			if ok != valid {
				t.Fatalf("ok=%v want %v", ok, valid)
			}
			if !slices.Equal(tc.values, before) {
				t.Fatal("changed input")
			}
			if !valid {
				if got != nil {
					t.Fatal("invalid k must return nil")
				}
				return
			}
			want := slices.Clone(tc.values)
			slices.Sort(want)
			slices.Reverse(want)
			want = want[:tc.k]
			if !slices.Equal(got, want) {
				t.Fatalf("got %v want %v", got, want)
			}
			if tc.k == 0 && got == nil {
				t.Fatal("valid zero selection must return an empty slice")
			}
			if len(got) > 0 {
				got[0] ^= 1
				if !slices.Equal(tc.values, before) {
					t.Fatal("result aliases input")
				}
			}
		})
	}
}
