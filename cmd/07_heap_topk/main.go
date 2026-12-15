// Дополнительный пример: выбирать несколько лучших значений без сортировки всего входа.
package main

import (
	"fmt"

	"github.com/rinatkh/classroom9/internal/heap"
)

func main() {
	input := []int{3, 1, 5, 5, 2, 9}
	// TopK хранит только k кандидатов. Повторяющиеся 5 остаются двумя элементами.
	best, ok := heap.TopK(input, 3)
	fmt.Printf("top-3=%v ok=%v input=%v\n", best, ok, input)
	// Пустой корректный выбор и неверное k — разные контракты.
	empty, ok := heap.TopK(input, 0)
	fmt.Printf("top-0=%v ok=%v\n", empty, ok)
	invalid, ok := heap.TopK(input, len(input)+1)
	fmt.Printf("invalid-k ok=%v result-is-nil=%v\n", ok, invalid == nil)
}
