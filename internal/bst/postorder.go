package bst

// PostOrder обходит Left, Right, Root: результат ребёнка готов раньше родителя.
// Применение — вычисления по дереву выражений или освобождение зависимостей снизу.
// Поддерживается конечное дерево без циклов/общих потомков, BST-порядок не нужен.
// O(n) времени; O(h+1) стека сверх возвращаемого O(n) результата. nil даёт пустой ответ.
func PostOrder(root *Node) []int {
	values := []int{}
	var visit func(*Node)
	visit = func(node *Node) {
		if node == nil {
			return // Базовый случай нужен для завершения каждой пустой ветви.
		}
		visit(node.Left)
		visit(node.Right)
		// В отличие от inorder/preorder, значение добавляется ПОСЛЕ обеих ветвей.
		values = append(values, node.Value)
	}
	visit(root)
	return values
}
