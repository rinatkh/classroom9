// Дополнительный пример: лист, один ребёнок, два ребёнка и отсутствующий ключ.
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
	fmt.Printf("before=%v len=%d\n", bst.InOrder(tree.Root()), tree.Len())
	// 1 — лист. После этого у 3 остаётся один ребёнок 6.
	// Корень 8 имеет две ветви; 999 отсутствует и ничего не меняет.
	for _, value := range []int{1, 3, 8, 999} {
		removed := tree.Delete(value)
		fmt.Printf("delete-%d=%v inorder=%v len=%d\n", value, removed, bst.InOrder(tree.Root()), tree.Len())
	}
}
