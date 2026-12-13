package graph

import (
	"errors"
	"fmt"
	"slices"
	"testing"
)

type fixture struct {
	name           string
	n              int
	directed       bool
	edges          [][2]int
	start, to      int
	bfs, dfs, path []int
}

func fixtures() []fixture {
	return []fixture{
		{"one", 1, false, nil, 0, 0, []int{0}, []int{0}, []int{0}},
		{"two", 2, false, [][2]int{{0, 1}}, 0, 1, []int{0, 1}, []int{0, 1}, []int{0, 1}},
		{"backwards-undirected", 2, false, [][2]int{{0, 1}}, 1, 0, []int{1, 0}, []int{1, 0}, []int{1, 0}},
		{"directed-no-reverse", 2, true, [][2]int{{0, 1}}, 1, 0, []int{1}, []int{1}, nil},
		{"disconnected", 3, false, [][2]int{{0, 1}}, 0, 2, []int{0, 1}, []int{0, 1}, nil},
		{"isolated-start", 3, false, [][2]int{{0, 1}}, 2, 2, []int{2}, []int{2}, []int{2}},
		{"self-loop", 2, false, [][2]int{{0, 0}, {0, 1}}, 0, 1, []int{0, 1}, []int{0, 1}, []int{0, 1}},
		{"duplicate-edge", 2, false, [][2]int{{0, 1}, {0, 1}}, 0, 1, []int{0, 1}, []int{0, 1}, []int{0, 1}},
		{"cycle", 3, false, [][2]int{{0, 1}, {1, 2}, {2, 0}}, 0, 2, []int{0, 1, 2}, []int{0, 1, 2}, []int{0, 2}},
		{"diamond", 4, false, [][2]int{{0, 1}, {0, 2}, {1, 3}, {2, 3}}, 0, 3, []int{0, 1, 2, 3}, []int{0, 1, 3, 2}, []int{0, 1, 3}},
		{"longer-dfs-route", 5, true, [][2]int{{0, 1}, {0, 2}, {1, 3}, {3, 4}, {2, 4}}, 0, 4, []int{0, 1, 2, 3, 4}, []int{0, 1, 3, 4, 2}, []int{0, 2, 4}},
		{"neighbors-in-insertion-order", 4, true, [][2]int{{0, 3}, {0, 1}, {0, 2}}, 0, 2, []int{0, 3, 1, 2}, []int{0, 3, 1, 2}, []int{0, 2}},
	}
}
func TestTraversalsAndPaths(t *testing.T) {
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
			got, err := g.BFS(tc.start)
			if err != nil || !slices.Equal(got, tc.bfs) {
				t.Fatalf("BFS %v err %v", got, err)
			}
			got, err = g.DFS(tc.start)
			if err != nil || !slices.Equal(got, tc.dfs) {
				t.Fatalf("DFS %v err %v", got, err)
			}
			path, ok, err := g.ShortestPath(tc.start, tc.to)
			if err != nil || ok != (tc.path != nil) || !slices.Equal(path, tc.path) {
				t.Fatalf("path %v %v %v", path, ok, err)
			}
			neighbors, err := g.Neighbors(tc.start)
			if err != nil {
				t.Fatal(err)
			}
			if len(neighbors) > 0 {
				first := neighbors[0]
				neighbors[0] = -999
				again, _ := g.Neighbors(tc.start)
				if again[0] != first {
					t.Fatal("alias")
				}
			}
			for v, ns := range g.adjacency {
				seen := map[int]bool{}
				for _, n := range ns {
					if !g.valid(n) || seen[n] {
						t.Fatal("invalid/duplicate")
					}
					seen[n] = true
					if !g.directed && !slices.Contains(g.adjacency[n], v) {
						t.Fatal("missing reverse")
					}
				}
			}
		})
	}
}
func TestInvalidVertexNoMutation(t *testing.T) {
	for _, pair := range [][2]int{{-1, 0}, {0, -1}, {3, 0}, {0, 3}, {4, 4}, {-4, -4}, {100, 1}, {1, 100}, {-2, 2}, {2, -2}, {9, -9}, {-9, 9}} {
		t.Run(fmt.Sprint(pair), func(t *testing.T) {
			g, _ := New(3, false)
			if !errors.Is(g.AddEdge(pair[0], pair[1]), ErrVertex) {
				t.Fatal("AddEdge")
			}
			for _, ns := range g.adjacency {
				if len(ns) != 0 {
					t.Fatal("partially mutated")
				}
			}
			bad := pair[0]
			if g.valid(bad) {
				bad = pair[1]
			}
			if _, err := g.BFS(bad); !errors.Is(err, ErrVertex) {
				t.Fatal("BFS")
			}
			if _, err := g.DFS(bad); !errors.Is(err, ErrVertex) {
				t.Fatal("DFS")
			}
			if _, err := g.Neighbors(bad); !errors.Is(err, ErrVertex) {
				t.Fatal("Neighbors")
			}
			if _, _, err := g.ShortestPath(pair[0], pair[1]); !errors.Is(err, ErrVertex) {
				t.Fatal("ShortestPath")
			}
		})
	}
}
func TestNew(t *testing.T) {
	for _, n := range []int{-100, -2, -1, 0, 1, 2, 3, 7, 10, 64, 100, 1000} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			g, err := New(n, true)
			if n < 0 {
				if g != nil || !errors.Is(err, ErrVertices) {
					t.Fatal("negative")
				}
			} else if err != nil || g.Len() != n {
				t.Fatal("Len")
			}
		})
	}
}
