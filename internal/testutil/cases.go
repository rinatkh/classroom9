// Package testutil содержит входы, а не реализации изучаемых алгоритмов.
package testutil

import "math"

type Case struct {
	Name   string
	Values []int
}

func Cases() []Case {
	return []Case{
		{"nil", nil}, {"empty", []int{}}, {"one-zero", []int{0}},
		{"one-negative", []int{-7}}, {"two-sorted", []int{1, 2}},
		{"two-reverse", []int{2, 1}}, {"two-equal", []int{4, 4}},
		{"negatives", []int{-3, -8, -1, -9}}, {"mixed", []int{5, -2, 0, 8, -2}},
		{"sorted", []int{1, 2, 3, 4, 5, 6}}, {"reverse", []int{6, 5, 4, 3, 2, 1}},
		{"duplicates", []int{3, 1, 3, 2, 1, 3}}, {"all-equal", []int{9, 9, 9, 9}},
		{"extreme-int", []int{math.MaxInt, 0, math.MinInt, math.MaxInt}},
		{"nearly-sorted", []int{1, 2, 4, 3, 5, 6}}, {"alternating", []int{8, 1, 7, 2, 6, 3, 5, 4}},
	}
}
