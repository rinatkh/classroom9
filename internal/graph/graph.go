// Package graph хранит список смежности с вершинами 0..V-1.
// Порядок соседей совпадает с порядком AddEdge, поэтому демонстрации воспроизводимы.
package graph

import (
	"errors"
	"slices"
)

// ErrVertices возвращается при попытке создать отрицательное число вершин.
var ErrVertices = errors.New("число вершин отрицательное")

// ErrVertex обозначает индекс вне [0,Len); данные не меняются при такой ошибке.
var ErrVertex = errors.New("вершина вне диапазона")

// Graph хранит соседей отдельно для каждой вершины. directed определяет направление.
// Пакет не потокобезопасен; во время обхода рёбра не меняют.
type Graph struct {
	adjacency [][]int
	directed  bool
}

// New выделяет V списков за O(V) времени и памяти; New(0,...) допустим.
// Вершины — целые 0..V-1, отдельные имена и автоматическое расширение не вводятся.
func New(vertices int, directed bool) (*Graph, error) {
	if vertices < 0 {
		return nil, ErrVertices
	}
	return &Graph{adjacency: make([][]int, vertices), directed: directed}, nil
}

// Len — количество вершин V, не число рёбер; O(1).
func (g *Graph) Len() int { return len(g.adjacency) }

// valid проверяется до индексирования adjacency; отрицательные номера не допустимы.
func (g *Graph) valid(v int) bool { return v >= 0 && v < g.Len() }

// AddEdge игнорирует повтор, допускает петлю. Для неориентированного графа
// добавляет обратную связь; петлю хранит один раз. Поиск повтора стоит O(deg(from))
// либо O(deg(from)+deg(to)) для неориентированного ребра. Рост слайсов тоже может
// копировать их содержимое; O(1) для каждого AddEdge здесь не обещается.
func (g *Graph) AddEdge(from, to int) error {
	// Сначала ОБЕ границы: иначе неориентированное ребро могло бы записаться наполовину.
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

// Neighbors отдаёт копию за O(deg(v)) времени и памяти, сохраняя порядок добавления.
// Вызывающий может менять копию, но не внутренний список соседей.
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
	// Даже если компонент маленький, visited выделяется сразу для всех V вершин.
	seen := make([]bool, g.Len())
	// queue одновременно является FIFO с индексом head и возвращаемым порядком BFS.
	queue := []int{start}
	seen[start] = true
	for head := 0; head < len(queue); head++ {
		for _, next := range g.adjacency[queue[head]] {
			if !seen[next] {
				// Пометка ДО append: другой путь к next не создаст второй элемент очереди.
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
		// Каждый вызов сначала помечает себя; возврат не снимает seen.
		seen[v] = true
		order = append(order, v)
		for _, next := range g.adjacency[v] {
			if !seen[next] {
				// Когда вызов завершится, цикл продолжится у прежней вершины v.
				visit(next)
			}
		}
	}
	visit(start)
	return order, nil
}

// ShortestPath находит путь с минимальным ЧИСЛОМ РЁБЕР. Все рёбра равнозначны.
// При разных весах такой BFS не решает задачу минимальной суммы весов.
// O(V+E) времени и O(V) дополнительной памяти, путь также до O(V).
// Нет пути: nil,false,nil. Некорректная вершина: nil,false,ErrVertex.
func (g *Graph) ShortestPath(from, to int) ([]int, bool, error) {
	if !g.valid(from) || !g.valid(to) {
		return nil, false, ErrVertex
	}
	// previous совмещает seen и предшественника. -1 значит «ещё не открыта».
	previous := make([]int, g.Len())
	for i := range previous {
		previous[i] = -1
	}
	// Самоссылка старта завершает обратный путь; from==to сразу даёт [from].
	previous[from] = from
	queue := []int{from}
	for head := 0; head < len(queue) && previous[to] == -1; head++ {
		for _, next := range g.adjacency[queue[head]] {
			if previous[next] == -1 {
				// Первый приход BFS минимален по числу рёбер; больше previous не меняем.
				previous[next] = queue[head]
				queue = append(queue, next)
			}
		}
	}
	if previous[to] == -1 {
		return nil, false, nil
	}
	// Идём по записанным предшественникам от цели к старту, затем разворачиваем.
	path := []int{to}
	for v := to; v != from; {
		v = previous[v]
		path = append(path, v)
	}
	slices.Reverse(path)
	return path, true, nil
}
