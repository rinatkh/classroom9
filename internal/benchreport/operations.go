package benchreport

import (
	"fmt"
	"strconv"
)

type operationSpec struct {
	Dimension          string
	Implementations    []string
	Title, Preparation string
	Comparable         bool
}

var specs = map[string]operationSpec{
	"BenchmarkHeap/build":         {"n", []string{"heapify", "push"}, "Построить heap из %d чисел", "Копирование/рост включены. Вход random, одинаковый seed. Повторный Push имеет O(n log n) худший случай, random может быть дешевле.", true},
	"BenchmarkHeap/build-reverse": {"n", []string{"heapify", "push"}, "Построить heap из %d убывающих чисел", "Вход descending, одинаков для обеих реализаций. Каждый новый минимум поднимается к корню. Allocation включён.", true},
	"BenchmarkHeap/drain":         {"n", []string{"heap", "linear", "sorted"}, "Построить и выдать все %d минимумов", "Все методы возвращают один sorted-поток. Heap строится и опустошается, Linear каждый раз ищет минимум, Sorted один раз сортирует. Это batch, не онлайн-очередь.", true},
	"BenchmarkSort/clone-sort":    {"n", []string{"heap", "slices"}, "Копировать и отсортировать %d чисел", "Один random-вход, самостоятельная копия внутри таймера, oracle после StopTimer.", true},
	"BenchmarkSort/sort-only":     {"n", []string{"heap", "slices"}, "Отсортировать %d чисел", "Копирование в рабочий массив вне таймера через Stop/StartTimer. Его время и allocation не входят в op.", true},
	"BenchmarkBST/build":          {"n", []string{"random", "chain"}, "Построить BST из %d уникальных ключей", "Это сравнение двух порядков вставки одних ключей. Sorted даёт цепочку, random-permutation зависит от seed. Результаты не означают гарантированной балансировки.", false},
	"BenchmarkBST/lookup-missing": {"n", []string{"random", "chain", "binary", "linear"}, "Один поиск среди %d ключей", "Все структуры готовы, target=n+1 отсутствует. Сортировка/построение исключены. BST sorted вытянуто вправо, map здесь не измеряется.", true},
	"BenchmarkGraph/traverse":     {"n", []string{"bfs", "dfs"}, "Обойти граф из %d вершин", "Один sparse directed граф: рёбра i→i+1 и i→i+7, все достижимы от 0. Построение исключено. Порядки BFS/DFS различаются.", false},
	"BenchmarkMemory/build":       {"n", []string{"slice", "heap", "bst"}, "Создать структуру из %d чисел", "Allocation включён. Slice хранит массив, Heap поддерживает минимум, BST поиск и порядок. Разные возможности: общего победителя нет.", false},
}
var roots = map[string]string{"heap": "BenchmarkHeap", "sort": "BenchmarkSort", "bst": "BenchmarkBST", "graph": "BenchmarkGraph", "memory": "BenchmarkMemory"}

func Pattern(kind string, size int, operation string) (string, error) {
	root, ok := roots[kind]
	if !ok || size < 0 {
		return "", fmt.Errorf("неизвестная группа или отрицательный size: %s/%d", kind, size)
	}
	pattern := "^" + root + "$"
	if operation != "" {
		if _, ok := specs[root+"/"+operation]; !ok {
			return "", fmt.Errorf("операция %q отсутствует в %s", operation, kind)
		}
		pattern += "/^" + operation + "$"
	}
	return pattern, nil
}
func SizeFilter(size int) string {
	if size == 0 {
		return ""
	}
	return strconv.Itoa(size)
}
func operationText(n Name) string { return fmt.Sprintf(specs[n.Root+"/"+n.Operation].Title, n.Size) }
