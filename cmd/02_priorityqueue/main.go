package main

import (
	"fmt"
	"github.com/rinatkh/classroom9/internal/priorityqueue"
)

func main() {
	var q priorityqueue.Queue
	for _, job := range []priorityqueue.Job{{Name: "report", Priority: 3}, {Name: "alert-A", Priority: 1}, {Name: "alert-B", Priority: 1}} {
		q.Enqueue(job)
	}
	for q.Len() > 0 {
		job, _ := q.Dequeue()
		fmt.Printf("%s priority=%d\n", job.Name, job.Priority)
	}
}
