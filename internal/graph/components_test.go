package graph

import (
	"errors"
	"reflect"
	"testing"
)

func TestConnectedComponents(t *testing.T) {
	cases := []struct {
		name     string
		n        int
		directed bool
		edges    [][2]int
		want     [][]int
	}{
		{"empty", 0, false, nil, [][]int{}}, {"one", 1, false, nil, [][]int{{0}}},
		{"two-isolated", 2, false, nil, [][]int{{0}, {1}}},
		{"connected-pair", 2, false, [][2]int{{0, 1}}, [][]int{{0, 1}}},
		{"three-isolated", 3, false, nil, [][]int{{0}, {1}, {2}}},
		{"last-isolated", 3, false, [][2]int{{0, 1}}, [][]int{{0, 1}, {2}}},
		{"first-isolated", 3, false, [][2]int{{1, 2}}, [][]int{{0}, {1, 2}}},
		{"cycle", 3, false, [][2]int{{0, 1}, {1, 2}, {2, 0}}, [][]int{{0, 1, 2}}},
		{"self-loop", 2, false, [][2]int{{0, 0}}, [][]int{{0}, {1}}},
		{"duplicate-edge", 2, false, [][2]int{{0, 1}, {0, 1}}, [][]int{{0, 1}}},
		{"two-pairs", 4, false, [][2]int{{0, 2}, {1, 3}}, [][]int{{0, 2}, {1, 3}}},
		{"neighbor-order", 4, false, [][2]int{{0, 3}, {0, 1}, {0, 2}}, [][]int{{0, 3, 1, 2}}},
		{"directed-rejected", 2, true, [][2]int{{0, 1}}, nil}, {"directed-empty-rejected", 0, true, nil, nil},
	}
	for _, tc := range cases {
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
			got, err := g.ConnectedComponents()
			if tc.directed {
				if got != nil || !errors.Is(err, ErrDirected) {
					t.Fatal("directed graph must be rejected")
				}
				return
			}
			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v err %v want %v", got, err, tc.want)
			}
			seen := map[int]bool{}
			for _, component := range got {
				for _, v := range component {
					if seen[v] {
						t.Fatal("duplicate vertex")
					}
					seen[v] = true
				}
			}
			if len(seen) != tc.n {
				t.Fatal("lost isolated vertex")
			}
			if len(got) > 0 {
				got[0][0] = -99
			}
			again, err := g.ConnectedComponents()
			if err != nil || !reflect.DeepEqual(again, tc.want) {
				t.Fatal("result aliases graph")
			}
		})
	}
}
