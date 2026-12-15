package heap

// TopK возвращает k наибольших значений по убыванию, учитывая повторы.
// Вход не меняется. k=0 даёт пустой ответ,true; k<0 или k>len(values) — nil,false.
// Это дополнительный пример: min-heap хранит только текущих k кандидатов.
// Для k>0 время O(n log(k+1)), память O(k), включая heap и результат.
func TopK(values []int, k int) ([]int, bool) {
	if k < 0 || k > len(values) {
		return nil, false
	}
	if k == 0 {
		return []int{}, true
	}

	// Первые k чисел задают начальных кандидатов. New копирует их, не меняя вход.
	candidates := New(values[:k])
	for _, value := range values[k:] {
		// Корень — САМЫЙ МАЛЕНЬКИЙ из выбранных. Больший претендент вытесняет его.
		minimum, _ := candidates.Peek() // k>0, heap здесь никогда не пуст.
		if value > minimum {
			// Сначала Pop: Push использует освободившийся слот, длина не превосходит k.
			candidates.Pop()
			candidates.Push(value)
		}
		// Инвариант: после каждого элемента heap содержит k наибольших из просмотренных.
		// Равное minimum число можно пропустить: количество выбранных значений сохраняется.
	}

	// Min-heap выдаёт по возрастанию. Заполняем ответ СПРАВА, чтобы получить убывание.
	result := make([]int, k)
	for i := k - 1; i >= 0; i-- {
		result[i], _ = candidates.Pop()
	}
	return result, true
}
