package main

import (
	"fmt"

	"github.com/rinatkh/classroom9/internal/bst"
)

// Сравниваем обходы одного дерева и высоту цепочки; Height считает рёбра.
func main() {
	var t bst.Tree
	for _, v := range []int{8, 3, 10, 1, 6, 9, 14} {
		t.Insert(v)
	}
	fmt.Printf("inorder=%v\npreorder=%v\nlevels=%v\nheight-edges=%d contains-6=%v\n", bst.InOrder(t.Root()), bst.PreOrder(t.Root()), bst.LevelOrder(t.Root()), bst.Height(t.Root()), t.Contains(6))
	// Insert не балансирует: на отсортированных ключах получается h=n-1.
	var chain bst.Tree
	for _, v := range []int{1, 2, 3, 4, 5} {
		chain.Insert(v)
	}
	fmt.Printf("sorted-input-height=%d\n", bst.Height(chain.Root()))
}
