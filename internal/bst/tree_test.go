package bst

import (
	"github.com/rinatkh/classroom9/internal/testutil"
	"slices"
	"testing"
)

func TestInsertContains(t *testing.T) {
	for _, tc := range testutil.Cases() {
		t.Run(tc.Name, func(t *testing.T) {
			var tree Tree
			unique := map[int]bool{}
			for _, v := range tc.Values {
				inserted := tree.Insert(v)
				if inserted == unique[v] {
					t.Fatal("duplicate/insert status")
				}
				unique[v] = true
				if !tree.Contains(v) {
					t.Fatal("missing inserted")
				}
			}
			if tree.Len() != len(unique) {
				t.Fatal("Len")
			}
			want := []int{}
			for v := range unique {
				want = append(want, v)
			}
			slices.Sort(want)
			if got := InOrder(tree.Root()); !slices.Equal(got, want) {
				t.Fatalf("ordering %v != %v", got, want)
			}
			for _, v := range []int{12345678, -12345678} {
				if tree.Contains(v) {
					t.Fatal("absent")
				}
			}
			if tree.Root() != nil {
				if !tree.Contains(tree.Root().Value) {
					t.Fatal("root")
				}
			}
		})
	}
}

type walkCase struct {
	name         string
	root         *Node
	in, pre, bfs []int
	height       int
}

func node(v int, l, r *Node) *Node { return &Node{Value: v, Left: l, Right: r} }
func walkCases() []walkCase {
	return []walkCase{
		{"empty", nil, []int{}, []int{}, []int{}, -1},
		{"one", node(5, nil, nil), []int{5}, []int{5}, []int{5}, 0},
		{"left", node(2, node(1, nil, nil), nil), []int{1, 2}, []int{2, 1}, []int{2, 1}, 1},
		{"right", node(1, nil, node(2, nil, nil)), []int{1, 2}, []int{1, 2}, []int{1, 2}, 1},
		{"balanced-three", node(2, node(1, nil, nil), node(3, nil, nil)), []int{1, 2, 3}, []int{2, 1, 3}, []int{2, 1, 3}, 1},
		{"left-chain", node(3, node(2, node(1, nil, nil), nil), nil), []int{1, 2, 3}, []int{3, 2, 1}, []int{3, 2, 1}, 2},
		{"right-chain", node(1, nil, node(2, nil, node(3, nil, nil))), []int{1, 2, 3}, []int{1, 2, 3}, []int{1, 2, 3}, 2},
		{"negative", node(-2, node(-3, nil, nil), node(-1, nil, nil)), []int{-3, -2, -1}, []int{-2, -3, -1}, []int{-2, -3, -1}, 1},
		{"non-bst", node(9, node(20, nil, nil), node(1, nil, nil)), []int{20, 9, 1}, []int{9, 20, 1}, []int{9, 20, 1}, 1},
		{"zero-repeat-general-tree", node(0, node(0, nil, nil), node(0, nil, nil)), []int{0, 0, 0}, []int{0, 0, 0}, []int{0, 0, 0}, 1},
		{"seven", node(4, node(2, node(1, nil, nil), node(3, nil, nil)), node(6, node(5, nil, nil), node(7, nil, nil))), []int{1, 2, 3, 4, 5, 6, 7}, []int{4, 2, 1, 3, 6, 5, 7}, []int{4, 2, 6, 1, 3, 5, 7}, 2},
		{"asymmetric", node(8, node(3, nil, node(6, node(4, nil, nil), nil)), node(10, nil, nil)), []int{3, 4, 6, 8, 10}, []int{8, 3, 6, 4, 10}, []int{8, 3, 10, 6, 4}, 3},
	}
}
func TestTraversalsAndHeight(t *testing.T) {
	for _, tc := range walkCases() {
		t.Run(tc.name, func(t *testing.T) {
			if a := InOrder(tc.root); !slices.Equal(a, tc.in) {
				t.Fatalf("InOrder %v", a)
			}
			if a := PreOrder(tc.root); !slices.Equal(a, tc.pre) {
				t.Fatalf("PreOrder %v", a)
			}
			if a := LevelOrder(tc.root); !slices.Equal(a, tc.bfs) {
				t.Fatalf("LevelOrder %v", a)
			}
			if a := Height(tc.root); a != tc.height {
				t.Fatalf("Height %d want %d", a, tc.height)
			}
			if a := InOrder(tc.root); !slices.Equal(a, tc.in) {
				t.Fatal("traversal changed input")
			}
		})
	}
}
