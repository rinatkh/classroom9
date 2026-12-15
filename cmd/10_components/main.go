// Дополнительный пример: один BFS не увидит вершины другой компоненты.
package main

import (
	"errors"
	"fmt"

	"github.com/rinatkh/classroom9/internal/graph"
)

func main() {
	g, err := graph.New(7, false)
	if err != nil {
		panic(err)
	}
	for _, edge := range [][2]int{{0, 1}, {1, 2}, {3, 4}, {4, 3}} {
		if err := g.AddEdge(edge[0], edge[1]); err != nil {
			panic(err)
		}
	}
	// 5 и 6 изолированы, но каждая всё равно является компонентой.
	parts, err := g.ConnectedComponents()
	if err != nil {
		panic(err)
	}
	fmt.Printf("components=%v count=%d\n", parts, len(parts))
	directed, err := graph.New(2, true)
	if err != nil {
		panic(err)
	}
	_, err = directed.ConnectedComponents()
	// Не выдаём обычные компоненты за сильную/слабую связность directed-графа.
	fmt.Printf("directed-rejected=%v\n", errors.Is(err, graph.ErrDirected))
}
