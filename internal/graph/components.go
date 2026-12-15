package graph

import "errors"

// ErrDirected сообщает, что операция определена только для неориентированного графа.
// Для directed нужно отдельно договориться о слабой или сильной связности.
var ErrDirected = errors.New("компоненты: нужен неориентированный граф")

// ConnectedComponents возвращает ВСЕ компоненты, включая изолированные вершины.
// Вершины внутри компоненты идут в BFS-порядке; компоненты начинаются с меньшего
// ещё не посещённого номера. Пустой граф даёт пустой результат,nil.
// O(V+E) времени, O(V) памяти сверх графа, включая результирующие списки.
func (g *Graph) ConnectedComponents() ([][]int, error) {
	if g.directed {
		return nil, ErrDirected
	}
	// Общий seen выделяется ОДИН раз. Отдельный BFS с новым seen для каждого старта
	// дал бы лишнюю квадратичную работу на графе из многих изолированных вершин.
	seen := make([]bool, g.Len())
	components := [][]int{}
	for start := 0; start < g.Len(); start++ {
		if seen[start] {
			continue
		}
		component := []int{start}
		seen[start] = true
		for head := 0; head < len(component); head++ {
			for _, next := range g.adjacency[component[head]] {
				if !seen[next] {
					seen[next] = true // До постановки: циклы и повторные пути безопасны.
					component = append(component, next)
				}
			}
		}
		components = append(components, component)
	}
	return components, nil
}
