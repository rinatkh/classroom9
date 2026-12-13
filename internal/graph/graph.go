// Package graph хранит список смежности с вершинами 0..V-1.
// Порядок соседей совпадает с порядком AddEdge, поэтому демонстрации воспроизводимы.
package graph

import (
	"errors"
	"slices"
)

var ErrVertices = errors.New("число вершин отрицательное")
var ErrVertex = errors.New("вершина вне диапазона")

type Graph struct {
	adjacency [][]int
	directed  bool
}

func New(vertices int, directed bool) (*Graph, error) {
	if vertices < 0 {
		return nil, ErrVertices
	}
	return &Graph{adjacency: make([][]int, vertices), directed: directed}, nil
}
func (g *Graph) Len() int         { return len(g.adjacency) }
func (g *Graph) valid(v int) bool { return v >= 0 && v < g.Len() }

// AddEdge игнорирует повтор, допускает петлю. Для неориентированного графа
// добавляет обратную связь; петлю хранит один раз. Проверка повтора O(deg).
func (g *Graph) AddEdge(from, to int) error {
	if !g.valid(from) || !g.valid(to) {
		return ErrVertex
	}
	if !slices.Contains(g.adjacency[from], to) {
		g.adjacency[from] = append(g.adjacency[from], to)
	}
	if !g.directed && from != to && !slices.Contains(g.adjacency[to], from) {
		g.adjacency[to] = append(g.adjacency[to], from)
	}
	return nil
}

// Neighbors отдаёт копию, чтобы вызывающий не мог незаметно испортить граф.
func (g *Graph) Neighbors(v int) ([]int, error) {
	if !g.valid(v) {
		return nil, ErrVertex
	}
	return append([]int(nil), g.adjacency[v]...), nil
}

// BFS помечает вершину В МОМЕНТ ПОСТАНОВКИ в очередь. Иначе общий потомок
// мог бы попасть в неё несколько раз. Недостижимые вершины не входят в ответ.
// С учётом выделения visited: O(V+E) времени, O(V) памяти сверх входа.
func (g *Graph) BFS(start int) ([]int, error) {
	if !g.valid(start) {
		return nil, ErrVertex
	}
	seen := make([]bool, g.Len())
	queue := []int{start}
	seen[start] = true
	for head := 0; head < len(queue); head++ {
		for _, next := range g.adjacency[queue[head]] {
			if !seen[next] {
				seen[next] = true
				queue = append(queue, next)
			}
		}
	}
	return queue, nil
}

// DFS использует стек вызовов. seen останавливает цикл и повторный общий путь.
// O(V+E), visited и рекурсия до O(V). Очень длинный путь требует памяти стека.
func (g *Graph) DFS(start int) ([]int, error) {
	if !g.valid(start) {
		return nil, ErrVertex
	}
	seen := make([]bool, g.Len())
	order := []int{}
	var visit func(int)
	visit = func(v int) {
		seen[v] = true
		order = append(order, v)
		for _, next := range g.adjacency[v] {
			if !seen[next] {
				visit(next)
			}
		}
	}
	visit(start)
	return order, nil
}

// ShortestPath находит путь с минимальным ЧИСЛОМ РЁБЕР. Все рёбра равнозначны.
// При разных весах такой BFS не решает задачу минимальной суммы весов.
func (g *Graph) ShortestPath(from, to int) ([]int, bool, error) {
	if !g.valid(from) || !g.valid(to) {
		return nil, false, ErrVertex
	}
	previous := make([]int, g.Len())
	for i := range previous {
		previous[i] = -1
	}
	previous[from] = from
	queue := []int{from}
	for head := 0; head < len(queue) && previous[to] == -1; head++ {
		for _, next := range g.adjacency[queue[head]] {
			if previous[next] == -1 {
				previous[next] = queue[head]
				queue = append(queue, next)
			}
		}
	}
	if previous[to] == -1 {
		return nil, false, nil
	}
	path := []int{to}
	for v := to; v != from; {
		v = previous[v]
		path = append(path, v)
	}
	slices.Reverse(path)
	return path, true, nil
}
