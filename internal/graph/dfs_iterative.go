package graph

// DFSIterative повторяет порядок рекурсивного DFS при том же порядке соседей.
// Дополнительный пример показывает, ЧТО сохраняет рекурсивный вызов: вершину и
// номер следующего соседа. Это не вариант «просто положить все номера в стек».
// O(V+E) времени, O(V) памяти для seen/стека/результата, без рекурсивных вызовов.
func (g *Graph) DFSIterative(start int) ([]int, error) {
	if !g.valid(start) {
		return nil, ErrVertex
	}
	type frame struct {
		vertex int
		next   int // С какого соседа продолжить после возврата из дочернего вызова.
	}
	seen := make([]bool, g.Len())
	seen[start] = true
	order := []int{start}
	stack := []frame{{vertex: start}}
	for len(stack) > 0 {
		last := len(stack) - 1
		top := &stack[last]
		if top.next == len(g.adjacency[top.vertex]) {
			// Соседи кончились: это return из visit(vertex). Продолжим кадр родителя.
			stack[last] = frame{}
			stack = stack[:last]
			continue
		}
		next := g.adjacency[top.vertex][top.next]
		top.next++ // Сохраняем место возврата ДО спуска.
		if seen[next] {
			continue
		}
		seen[next] = true
		order = append(order, next)
		stack = append(stack, frame{vertex: next})
		// После append не используем top: рост массива мог заменить backing array.
	}
	return order, nil
}
