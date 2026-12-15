package bst

import (
	"reflect"
	"slices"
	"testing"
)

func TestPostOrder(t *testing.T) {
	wants := map[string][]int{
		"empty": {}, "one": {5}, "left": {1, 2}, "right": {2, 1},
		"balanced-three": {1, 3, 2}, "left-chain": {1, 2, 3}, "right-chain": {3, 2, 1},
		"negative": {-3, -1, -2}, "non-bst": {20, 1, 9}, "zero-repeat-general-tree": {0, 0, 0},
		"seven": {1, 3, 2, 5, 7, 6, 4}, "asymmetric": {4, 6, 3, 10, 8},
	}
	for _, tc := range walkCases() {
		t.Run(tc.name, func(t *testing.T) {
			before := map[*Node]Node{}
			var save func(*Node)
			save = func(n *Node) {
				if n != nil {
					before[n] = *n
					save(n.Left)
					save(n.Right)
				}
			}
			save(tc.root)
			got := PostOrder(tc.root)
			want, ok := wants[tc.name]
			if !ok || !slices.Equal(got, want) {
				t.Fatalf("got %v want %v", got, want)
			}
			if len(got) > 0 {
				got[0] ^= 1
			}
			for n, value := range before {
				if !reflect.DeepEqual(*n, value) {
					t.Fatal("traversal changed the tree")
				}
			}
			if !slices.Equal(PostOrder(tc.root), want) {
				t.Fatal("result is not independent")
			}
		})
	}
}
