// Дополнительный пример: явный кадр хранит место возврата рекурсивного DFS.
package main

import (
	"fmt"
	"slices"

	"github.com/rinatkh/classroom9/internal/graph"
)

func main() {
	g, err := graph.New(6, false)
	if err != nil {
		panic(err)
	}
	for _, edge := range [][2]int{{0, 1}, {0, 2}, {1, 3}, {2, 3}, {3, 4}} {
		if err := g.AddEdge(edge[0], edge[1]); err != nil {
			panic(err)
		}
	}
	recursive, err := g.DFS(0)
	if err != nil {
		panic(err)
	}
	iterative, err := g.DFSIterative(0)
	if err != nil {
		panic(err)
	}
	fmt.Printf("recursive=%v\niterative=%v\nsame-order=%v\n", recursive, iterative, slices.Equal(recursive, iterative))
}
