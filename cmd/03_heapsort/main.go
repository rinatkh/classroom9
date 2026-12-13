package main

import (
	"fmt"
	"github.com/rinatkh/classroom9/internal/heapsort"
)

func main() {
	values := []int{4, 1, 3, 2}
	fmt.Printf("before=%v\n", values)
	heapsort.Sort(values)
	fmt.Printf("after=%v\n", values)
}
