package main

import (
	"fmt"
	"github.com/rinatkh/classroom9/internal/heap"
)

func main() {
	input := []int{1, 3, 4, 9, 7}
	h := heap.New(input)
	fmt.Printf("input=%v heap=%v\n", input, h.Values())
	h.Push(0)
	fmt.Printf("push-0=%v\n", h.Values())
	values := []int{}
	for h.Len() > 0 {
		value, _ := h.Pop()
		values = append(values, value)
	}
	fmt.Printf("pop-order=%v empty-len=%d\n", values, h.Len())
}
