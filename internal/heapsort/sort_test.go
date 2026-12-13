package heapsort

import (
	"fmt"
	"github.com/rinatkh/classroom9/internal/dataset"
	"github.com/rinatkh/classroom9/internal/testutil"
	"slices"
	"testing"
)

func TestSort(t *testing.T) {
	for _, tc := range testutil.Cases() {
		t.Run(tc.Name, func(t *testing.T) {
			got := slices.Clone(tc.Values)
			want := slices.Clone(tc.Values)
			slices.Sort(want)
			var first *int
			if len(got) > 0 {
				first = &got[0]
			}
			Sort(got)
			if !slices.Equal(got, want) {
				t.Fatalf("got %v want %v", got, want)
			}
			if first != nil && first != &got[0] {
				t.Fatal("not in place")
			}
		})
	}
}
func TestLargerInputs(t *testing.T) {
	for _, n := range []int{3, 7, 16, 31, 64, 127, 256, 511, 1000, 2048, 10000, 50000} {
		t.Run(fmtSize(n), func(t *testing.T) {
			a := dataset.GenerateRandomSlice(n)
			want := slices.Clone(a)
			slices.Sort(want)
			Sort(a)
			if !slices.Equal(a, want) {
				t.Fatal("oracle")
			}
		})
	}
}
func fmtSize(n int) string { return fmt.Sprintf("n=%d", n) }
