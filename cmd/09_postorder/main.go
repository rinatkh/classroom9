// Дополнительный пример: отличается место добавления Root, а не само дерево.
package main

import (
	"fmt"

	"github.com/rinatkh/classroom9/internal/bst"
)

func main() {
	var tree bst.Tree
	for _, value := range []int{8, 3, 10, 1, 6, 9, 14} {
		tree.Insert(value)
	}
	// Все три функции только читают одни и те же связи.
	fmt.Printf("preorder=%v\n", bst.PreOrder(tree.Root()))
	fmt.Printf("inorder=%v\n", bst.InOrder(tree.Root()))
	fmt.Printf("postorder=%v\n", bst.PostOrder(tree.Root()))
}
