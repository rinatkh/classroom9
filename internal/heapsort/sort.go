// Package heapsort завершает сравнение сортировок занятия 7.
package heapsort

// Sort сортирует числа на месте по возрастанию. nil и пустой вход допустимы.
// Max-heap переносит максимум в конец, граница неотсортированной части убывает.
// Лучший случай all-equal O(n), средний/худший O(n log n) для этой версии.
// Дополнительная память O(1), обычная сортировка неустойчива.
func Sort(values []int) {
	// Этап 1: bottom-up max-heapify, O(n). Листья уже являются корректными heap.
	for i := len(values)/2 - 1; i >= 0; i-- {
		down(values, i, len(values))
	}
	// Этап 2: максимум уходит в готовый хвост справа.
	// Внутри down граница end ИСКЛЮЧЕНА: готовый хвост больше нельзя трогать.
	for end := len(values) - 1; end > 0; end-- {
		values[0], values[end] = values[end], values[0]
		down(values, 0, end)
	}
}

// down восстанавливает max-heap на [0,end), проходя один путь за O(log end).
// Дочерние поддеревья уже heap. Выбираем БОЛЬШЕГО ребёнка: min-heap дал бы иной порядок.
// Итеративная версия хранит только индексы, поэтому дополнительная память O(1).
func down(values []int, i, end int) {
	for i < end/2 {
		// i<end/2 гарантирует существование левого ребёнка и безопасный индекс.
		child := 2*i + 1
		if child+1 < end && values[child+1] > values[child] {
			child++
		}
		// Ранний выход важен для all-equal: каждое просеивание тогда O(1).
		if values[i] >= values[child] {
			return
		}
		values[i], values[child] = values[child], values[i]
		i = child
	}
}
