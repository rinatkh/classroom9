package main

import (
	"fmt"

	"github.com/rinatkh/classroom9/internal/graph"
)

// В одном примере есть цикл, общий путь к 3 и недостижимая вершина 5.
func main() {
	// false задаёт неориентированный граф: каждое обычное ребро записывается в обе стороны.
	g, err := graph.New(6, false)
	if err != nil {
		panic(err)
	}
	for _, e := range [][2]int{{0, 1}, {0, 2}, {1, 3}, {2, 3}, {3, 4}} {
		if err := g.AddEdge(e[0], e[1]); err != nil {
			panic(err)
		}
	}
	// Порядок соседей задаётся AddEdge; seen предотвращает повторный обход цикла.
	bfs, err := g.BFS(0)
	if err != nil {
		panic(err)
	}
	dfs, err := g.DFS(0)
	if err != nil {
		panic(err)
	}
	// ok отвечает за достижимость, err — за корректность номеров вершин.
	path, ok, err := g.ShortestPath(0, 4)
	if err != nil {
		panic(err)
	}
	fmt.Printf("BFS=%v\nDFS=%v\npath-0-4=%v found=%v\n", bfs, dfs, path, ok)
	_, ok, err = g.ShortestPath(0, 5)
	if err != nil {
		panic(err)
	}
	fmt.Printf("path-0-5 found=%v\n", ok)
}
