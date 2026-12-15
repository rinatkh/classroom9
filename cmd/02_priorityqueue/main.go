package main

import (
	"fmt"

	"github.com/rinatkh/classroom9/internal/priorityqueue"
)

// Enqueue — добавить ожидающее задание; Dequeue — извлечь следующее по приоритету.
func main() {
	// Нулевое значение готово к работе: конструктор ради пустого слайса не нужен.
	var q priorityqueue.Queue
	for _, job := range []priorityqueue.Job{{Name: "report", Priority: 3}, {Name: "alert-A", Priority: 1}, {Name: "alert-B", Priority: 1}} {
		q.Enqueue(job)
	}
	// alert-A и alert-B равны по Priority: их FIFO сохраняет внутренний sequence.
	for q.Len() > 0 {
		job, _ := q.Dequeue()
		fmt.Printf("%s priority=%d\n", job.Name, job.Priority)
	}
}
