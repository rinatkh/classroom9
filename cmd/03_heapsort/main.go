package main

import (
	"fmt"

	"github.com/rinatkh/classroom9/internal/heapsort"
)

// Полный алгоритм находится в internal/heapsort/sort.go, cmd только показывает эффект.
func main() {
	values := []int{4, 1, 3, 2}
	fmt.Printf("before=%v\n", values)
	// Sort меняет этот же слайс. Готовый хвост справа исключается из следующего down.
	heapsort.Sort(values)
	fmt.Printf("after=%v\n", values)
}
