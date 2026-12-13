package dataset

import (
	"fmt"
	"slices"
	"testing"
)

func TestGenerators(t *testing.T) {
	for _, n := range []int{-10, -1, 0, 1, 2, 3, 7, 10, 31, 100, 1000, 10000} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			a, b := GenerateRandomSlice(n), GenerateRandomSlice(n)
			if len(a) != max(n, 0) || !slices.Equal(a, b) {
				t.Fatal("determinism/size")
			}
			if len(a) > 0 {
				a[0] = 123456789
				if b[0] == a[0] {
					t.Fatal("alias")
				}
			}
			p, q := Permutation(n), Permutation(n)
			if len(p) != max(n, 0) || !slices.Equal(p, q) {
				t.Fatal("permutation seed")
			}
			slices.Sort(p)
			for i, v := range p {
				if i != v {
					t.Fatal("not permutation")
				}
			}
		})
	}
}
