// Package priorityqueue применяет стандартный container/heap к приоритетам.
// Меньшее число обслуживается первым, равный приоритет сохраняет порядок прихода.
package priorityqueue

import "container/heap"

type Job struct {
	Name     string
	Priority int
}
type entry struct {
	job      Job
	sequence uint64
}
type entries []entry

func (e entries) Len() int { return len(e) }
func (e entries) Less(i, j int) bool {
	if e[i].job.Priority != e[j].job.Priority {
		return e[i].job.Priority < e[j].job.Priority
	}
	return e[i].sequence < e[j].sequence
}
func (e entries) Swap(i, j int) { e[i], e[j] = e[j], e[i] }

// Эти Push/Pop — адаптер интерфейса: добавить/снять ПОСЛЕДНИЙ слот.
// Перестановки дерева выполняют функции heap.Push и heap.Pop ниже.
func (e *entries) Push(value any) { *e = append(*e, value.(entry)) }
func (e *entries) Pop() any {
	a := *e
	last := len(a) - 1
	value := a[last]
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

func (q *Queue) Len() int { return q.values.Len() }
func (q *Queue) Enqueue(job Job) {
	heap.Push(&q.values, entry{job: job, sequence: q.next})
	q.next++
}
func (q *Queue) Peek() (Job, bool) {
	if q.Len() == 0 {
		return Job{}, false
	}
	return q.values[0].job, true
}
func (q *Queue) Dequeue() (Job, bool) {
	if q.Len() == 0 {
		return Job{}, false
	}
	return heap.Pop(&q.values).(entry).job, true
}
