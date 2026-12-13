// Package heap реализует двоичную min-heap: родитель не больше своих детей.
// Это структура данных на слайсе, а не область памяти heap в Go runtime.
// Нулевое значение готово к работе. Одновременный доступ требует синхронизации.
package heap

// Min хранит полное двоичное дерево в порядке уровней. Весь слайс не отсортирован.
// После первого изменения Min нельзя копировать: копии разделят базовый массив.
type Min struct{ values []int }

// New копирует вход и восстанавливает инвариант снизу вверх за O(n).
// Вход не меняется. Суммарная память копии O(n), стек просеивания O(1).
func New(values []int) *Min {
	h := &Min{values: append([]int(nil), values...)}
	for i := len(h.values)/2 - 1; i >= 0; i-- {
		h.siftDown(i)
	}
	return h
}
func (h *Min) Len() int { return len(h.values) }

// Peek читает минимум за O(1). false обозначает пустоту, поэтому 0 допустим.
func (h *Min) Peek() (int, bool) {
	if h.Len() == 0 {
		return 0, false
	}
	return h.values[0], true
}

// Values возвращает независимый снимок, O(n) времени и памяти.
func (h *Min) Values() []int { return append([]int(nil), h.values...) }

// Push добавляет лист, затем поднимает его до подходящего родителя.
// Сравнения O(log n) в худшем случае. append при росте массива может скопировать
// O(n) чисел; O(log n) для динамической структуры относится к серии операций.
func (h *Min) Push(value int) {
	h.values = append(h.values, value)
	for i := h.Len() - 1; i > 0; {
		parent := (i - 1) / 2
		if h.values[parent] <= h.values[i] {
			break
		}
		h.values[parent], h.values[i] = h.values[i], h.values[parent]
		i = parent
	}
}

// Pop возвращает минимум, переносит последний лист в корень и просеивает вниз.
// Последний слот очищается до уменьшения длины. Время O(log n), доп. память O(1).
func (h *Min) Pop() (int, bool) {
	if h.Len() == 0 {
		return 0, false
	}
	value := h.values[0]
	last := h.Len() - 1
	h.values[0] = h.values[last]
	h.values[last] = 0
	h.values = h.values[:last]
	if h.Len() > 0 {
		h.siftDown(0)
	}
	return value, true
}

// siftDown меняет местами родителя с меньшим ребёнком. Поддеревья детей уже heap.
// i < n/2 означает наличие левого ребёнка и защищает вычисление 2*i+1 от overflow.
func (h *Min) siftDown(i int) {
	n := h.Len()
	for i < n/2 {
		child := 2*i + 1
		if child+1 < n && h.values[child+1] < h.values[child] {
			child++
		}
		if h.values[i] <= h.values[child] {
			break
		}
		h.values[i], h.values[child] = h.values[child], h.values[i]
		i = child
	}
}
