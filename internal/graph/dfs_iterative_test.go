package graph

import (
	"errors"
	"slices"
	"testing"
)

func TestDFSIterative(t *testing.T) {
	for _, tc := range fixtures() {
		t.Run(tc.name, func(t *testing.T) {
			g, err := New(tc.n, tc.directed)
			if err != nil {
				t.Fatal(err)
			}
			for _, edge := range tc.edges {
				if err := g.AddEdge(edge[0], edge[1]); err != nil {
					t.Fatal(err)
				}
			}
			got, err := g.DFSIterative(tc.start)
			if err != nil || !slices.Equal(got, tc.dfs) {
				t.Fatalf("iterative %v err %v want %v", got, err, tc.dfs)
			}
			recursive, err := g.DFS(tc.start)
			if err != nil || !slices.Equal(got, recursive) {
				t.Fatal("recursive/iterative order differs")
			}
			if len(got) > 0 {
				got[0] = -99
			}
			again, err := g.DFSIterative(tc.start)
			if err != nil || !slices.Equal(again, tc.dfs) {
				t.Fatal("traversal changed graph")
			}
		})
	}
}

func TestDFSIterativeInvalidStart(t *testing.T) {
	for _, tc := range []struct {
		name     string
		n, start int
	}{
		{"empty", 0, 0}, {"negative", 3, -1}, {"too-large", 3, 3}, {"far-negative", 3, -99},
		{"far-positive", 3, 100}, {"one-negative", 1, -1}, {"one-upper-bound", 1, 1},
		{"empty-negative", 0, -1}, {"empty-positive", 0, 1}, {"last-plus-one", 10, 10},
		{"large-upper-bound", 100, 100}, {"large-negative", 100, -2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, err := New(tc.n, false)
			if err != nil {
				t.Fatal(err)
			}
			got, err := g.DFSIterative(tc.start)
			if got != nil || !errors.Is(err, ErrVertex) {
				t.Fatalf("got %v err %v", got, err)
			}
		})
	}
}

func TestDFSIterativeLongChain(t *testing.T) {
	const n = 5000
	g, err := New(n, true)
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i < n; i++ {
		if err := g.AddEdge(i-1, i); err != nil {
			t.Fatal(err)
		}
	}
	got, err := g.DFSIterative(0)
	if err != nil || len(got) != n {
		t.Fatalf("length %d err %v", len(got), err)
	}
	for i, v := range got {
		if i != v {
			t.Fatalf("position %d value %d", i, v)
		}
	}
}
