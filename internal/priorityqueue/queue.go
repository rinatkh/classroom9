// Package priorityqueue применяет стандартный container/heap к приоритетам.
// Меньшее число обслуживается первым, равный приоритет сохраняет порядок прихода.
package priorityqueue

import "container/heap"

// Job — одно задание. Меньшее Priority важнее; имя на порядок не влияет.
// Это учебные значения, очередь не исполняет функции и не запускает горутины.
type Job struct {
	Name     string
	Priority int
}

// entry добавляет внутренний порядковый номер: пользователю не нужно хранить его самому.
type entry struct {
	job      Job
	sequence uint64
}

// entries — адаптер heap.Interface. Сам слайс не умеет выбирать минимум.
type entries []entry

// Len и Swap — операции хранения, которые вызывает алгоритм container/heap.
func (e entries) Len() int { return len(e) }

// Less задаёт строгий порядок пары (Priority, sequence).
// При равном приоритете меньший sequence сохраняет FIFO, хотя heap сам неустойчив.
func (e entries) Less(i, j int) bool {
	if e[i].job.Priority != e[j].job.Priority {
		return e[i].job.Priority < e[j].job.Priority
	}
	return e[i].sequence < e[j].sequence
}

// Swap переставляет два готовых entry за O(1), сохраняя priority вместе с sequence.
func (e entries) Swap(i, j int) { e[i], e[j] = e[j], e[i] }

// Эти Push/Pop — адаптер интерфейса: добавить/снять ПОСЛЕДНИЙ слот.
// Перестановки дерева выполняют функции heap.Push и heap.Pop ниже.
// Push получает именно entry от Queue.Enqueue; type assertion — контракт адаптера.
// Нельзя вызывать этот метод вместо heap.Push: просеивание здесь не выполняется.
func (e *entries) Push(value any) { *e = append(*e, value.(entry)) }

// Pop снимает последний слот, подготовленный heap.Pop. Предусловие: entries не пуст.
func (e *entries) Pop() any {
	a := *e
	last := len(a) - 1
	value := a[last]
	// Убираем старую строку Name из backing array до уменьшения длины.
	a[last] = entry{}
	*e = a[:last]
	return value
}

// Queue не копируют после первого Enqueue. Нулевое значение готово к работе.
// Учебная последовательность ограничена менее 2^64 добавлений за жизнь Queue.
type Queue struct {
	values entries
	next   uint64
}

// Len возвращает число ожидающих заданий за O(1), не размер выделенной ёмкости.
func (q *Queue) Len() int { return q.values.Len() }

// Enqueue добавляет задание и назначает ему следующий sequence.
// Просеивание O(log n), отдельное расширение слайса может стоить O(n);
// амортизированная оценка серии Enqueue — O(log n) на операцию.
func (q *Queue) Enqueue(job Job) {
	heap.Push(&q.values, entry{job: job, sequence: q.next})
	q.next++
}

// Peek читает следующее по приоритету задание за O(1), не удаляя его.
// false означает пустоту; нулевые поля Job могут быть настоящими данными.
func (q *Queue) Peek() (Job, bool) {
	if q.Len() == 0 {
		return Job{}, false
	}
	return q.values[0].job, true
}

// Dequeue извлекает следующее задание за O(log n), дополнительная память O(1).
// Публичная проверка защищает heap.Pop от пустого контейнера.
func (q *Queue) Dequeue() (Job, bool) {
	if q.Len() == 0 {
		return Job{}, false
	}
	return heap.Pop(&q.values).(entry).job, true
}
