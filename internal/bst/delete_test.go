package bst

import (
	"slices"
	"testing"
)

// Проверяем глобальный порядок, отсутствие циклов/общих потомков и размер.
// Границы — указатели на int, поэтому min/max int не требуют value±1.
func assertStrictTree(t *testing.T, tree *Tree, expected map[int]bool) {
	t.Helper()
	seen := map[*Node]bool{}
	var visit func(*Node, *int, *int)
	visit = func(n *Node, low, high *int) {
		if n == nil {
			return
		}
		if seen[n] {
			t.Fatal("cycle or shared child")
		}
		seen[n] = true
		if low != nil && n.Value <= *low || high != nil && n.Value >= *high {
			t.Fatal("global BST invariant")
		}
		if !expected[n.Value] {
			t.Fatalf("unexpected key %d", n.Value)
		}
		visit(n.Left, low, &n.Value)
		visit(n.Right, &n.Value, high)
	}
	visit(tree.Root(), nil, nil)
	if len(seen) != len(expected) || tree.Len() != len(expected) {
		t.Fatal("size/key loss")
	}
	want := []int{}
	for value := range expected {
		want = append(want, value)
	}
	slices.Sort(want)
	if got := InOrder(tree.Root()); !slices.Equal(got, want) {
		t.Fatalf("inorder %v want %v", got, want)
	}
}

func TestDelete(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	cases := []struct {
		name   string
		values []int
		target int
	}{
		{"empty", nil, 3}, {"one", []int{5}, 5}, {"missing", []int{2, 1, 3}, 9},
		{"leaf-left", []int{5, 2, 8}, 2}, {"leaf-right", []int{5, 2, 8}, 8},
		{"root-only-left", []int{5, 2}, 5}, {"root-only-right", []int{5, 8}, 5},
		{"inner-only-left", []int{8, 4, 10, 2}, 4}, {"inner-only-right", []int{8, 4, 10, 6}, 4},
		{"direct-successor-with-right", []int{5, 2, 8, 9}, 5},
		{"deep-successor", []int{8, 3, 12, 10, 14, 9}, 8},
		{"deep-successor-has-right", []int{8, 3, 15, 10, 18, 12}, 8},
		{"negative", []int{-5, -8, -2, -3}, -5},
		{"extreme-root", []int{maxInt, -maxInt - 1, 0}, maxInt},
		{"duplicates-ignored", []int{4, 2, 6, 2, 4}, 4},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var tree Tree
			keys := map[int]bool{}
			for _, value := range tc.values {
				tree.Insert(value)
				keys[value] = true
			}
			existed := keys[tc.target]
			if tree.Delete(tc.target) != existed {
				t.Fatal("deletion status")
			}
			delete(keys, tc.target)
			assertStrictTree(t, &tree, keys)
			if tree.Contains(tc.target) {
				t.Fatal("deleted key is still present")
			}
			if tree.Delete(tc.target) {
				t.Fatal("second deletion must report absence")
			}
			assertStrictTree(t, &tree, keys)
			// Продолжаем использовать дерево после удаления, включая пустой корень.
			tree.Insert(tc.target)
			keys[tc.target] = true
			assertStrictTree(t, &tree, keys)
		})
	}
}

func TestDeleteClearsDetachedNode(t *testing.T) {
	var tree Tree
	for _, value := range []int{8, 3, 15, 10, 18, 12} {
		tree.Insert(value)
	}
	successor := tree.Root().Right.Left
	if !tree.Delete(8) {
		t.Fatal("missing root")
	}
	if successor.Left != nil || successor.Right != nil {
		t.Fatal("detached successor retains links")
	}
	assertStrictTree(t, &tree, map[int]bool{3: true, 10: true, 12: true, 15: true, 18: true})
}
