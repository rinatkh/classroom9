// Package heapsort завершает сравнение сортировок занятия 7.
package heapsort

// Sort сортирует числа на месте по возрастанию. nil и пустой вход допустимы.
// Max-heap переносит максимум в конец, граница неотсортированной части убывает.
// Лучший случай all-equal O(n), средний/худший O(n log n) для этой версии.
// Дополнительная память O(1), обычная сортировка неустойчива.
func Sort(values []int) {
	for i := len(values)/2 - 1; i >= 0; i-- {
		down(values, i, len(values))
	}
	for end := len(values) - 1; end > 0; end-- {
		values[0], values[end] = values[end], values[0]
		down(values, 0, end)
	}
}

// end не входит в heap. Выбираем БОЛЬШЕГО ребёнка, чтобы максимум оказался выше.
func down(values []int, i, end int) {
	for i < end/2 {
		child := 2*i + 1
		if child+1 < end && values[child+1] > values[child] {
			child++
		}
		if values[i] >= values[child] {
			return
		}
		values[i], values[child] = values[child], values[i]
		i = child
	}
}
