// Package dataset создаёт одинаковые данные вне измеряемого тела benchmark.
package dataset

import "math/rand"

// GenerateRandomSlice возвращает воспроизводимые числа, не меняя global seed.
// n<=0 даёт пустой слайс. Seed=7 нужен для сравнения, криптографии здесь нет.
func GenerateRandomSlice(n int) []int {
	if n <= 0 {
		return []int{}
	}
	result := make([]int, n)
	random := rand.New(rand.NewSource(7))
	for i := range result {
		result[i] = random.Intn(2000001) - 1000000
	}
	return result
}

// Permutation содержит уникальные ключи 0..n-1 для BST: повторы не уменьшают n.
func Permutation(n int) []int {
	if n <= 0 {
		return []int{}
	}
	return rand.New(rand.NewSource(7)).Perm(n)
}
