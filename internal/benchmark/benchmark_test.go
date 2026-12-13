// Здесь измеряется конкретная операция. Данные и oracle готовятся до таймера.
package benchmark

import (
	"fmt"
	"github.com/rinatkh/classroom9/internal/bst"
	"github.com/rinatkh/classroom9/internal/dataset"
	"github.com/rinatkh/classroom9/internal/graph"
	"github.com/rinatkh/classroom9/internal/heap"
	"github.com/rinatkh/classroom9/internal/heapsort"
	"github.com/rinatkh/classroom9/internal/testutil"
	"os"
	"slices"
	"strconv"
	"testing"
)

var sinkUint uint64
var sinkBool bool
var sinkHeap *heap.Min
var sinkTree *bst.Tree
var sinkInts []int

func selected(b *testing.B, n int) bool {
	b.Helper()
	s := os.Getenv("LESSON9_BENCH_SIZE")
	if s == "" {
		return true
	}
	want, err := strconv.Atoi(s)
	if err != nil || want <= 0 {
		b.Fatalf("LESSON9_BENCH_SIZE: %q", s)
	}
	return want == n
}
func checksum(values []int) uint64 {
	var sum uint64
	for _, v := range values {
		sum = sum*1099511628211 + uint64(v)
	}
	return sum
}

// drain измеряет весь пакет: построение структуры и выдачу ВСЕХ n минимумов.
// Линейная версия удаляет swap-last: порядок хранения до следующего поиска не нужен.
func drain(values []int, impl string) uint64 {
	var sum uint64
	switch impl {
	case "heap":
		h := heap.New(values)
		for h.Len() > 0 {
			v, _ := h.Pop()
			sum = sum*1099511628211 + uint64(v)
		}
	case "linear":
		a := slices.Clone(values)
		for len(a) > 0 {
			m := 0
			for i := 1; i < len(a); i++ {
				if a[i] < a[m] {
					m = i
				}
			}
			sum = sum*1099511628211 + uint64(a[m])
			a[m] = a[len(a)-1]
			a = a[:len(a)-1]
		}
	case "sorted":
		a := slices.Clone(values)
		slices.Sort(a)
		sum = checksum(a)
	}
	return sum
}
func BenchmarkHeap(b *testing.B) {
	for _, n := range []int{128, 1024, 4096} {
		if !selected(b, n) {
			continue
		}
		base := dataset.GenerateRandomSlice(n)
		for _, operation := range []string{"build", "build-reverse"} {
			values := base
			if operation == "build-reverse" {
				values = make([]int, n)
				for i := range values {
					values[i] = n - i
				}
			}
			for _, impl := range []string{"heapify", "push"} {
				b.Run(fmt.Sprintf("%s/%s/n=%d", operation, impl, n), func(b *testing.B) {
					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						if impl == "heapify" {
							sinkHeap = heap.New(values)
						} else {
							h := new(heap.Min)
							for _, v := range values {
								h.Push(v)
							}
							sinkHeap = h
						}
					}
					b.StopTimer()
					v, ok := sinkHeap.Peek()
					if !ok || sinkHeap.Len() != n || v != slices.Min(values) {
						b.Fatal("bad build")
					}
				})
			}
		}
		want := slices.Clone(base)
		slices.Sort(want)
		expected := checksum(want)
		for _, impl := range []string{"heap", "linear", "sorted"} {
			b.Run(fmt.Sprintf("drain/%s/n=%d", impl, n), func(b *testing.B) {
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					sinkUint = drain(base, impl)
				}
				b.StopTimer()
				if sinkUint != expected {
					b.Fatal("drain oracle")
				}
			})
		}
	}
}

func BenchmarkSort(b *testing.B) {
	for _, n := range []int{100, 1000, 10000} {
		if !selected(b, n) {
			continue
		}
		base := dataset.GenerateRandomSlice(n)
		want := slices.Clone(base)
		slices.Sort(want)
		for _, mode := range []string{"clone-sort", "sort-only"} {
			for _, impl := range []string{"heap", "slices"} {
				b.Run(fmt.Sprintf("%s/%s/n=%d", mode, impl, n), func(b *testing.B) {
					var sort func([]int)
					if impl == "heap" {
						sort = heapsort.Sort
					} else {
						sort = slices.Sort[[]int, int]
					}
					work := make([]int, n)
					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						if mode == "sort-only" {
							b.StopTimer()
							copy(work, base)
							b.StartTimer()
						} else {
							work = slices.Clone(base)
						}
						sort(work)
						sinkInts = work
					}
					b.StopTimer()
					if !slices.Equal(work, want) {
						b.Fatal("sort oracle")
					}
				})
			}
		}
	}
}

func buildTree(values []int) *bst.Tree {
	t := new(bst.Tree)
	for _, v := range values {
		t.Insert(v)
	}
	return t
}
func BenchmarkBST(b *testing.B) {
	for _, n := range []int{128, 1024, 4096} {
		if !selected(b, n) {
			continue
		}
		random := dataset.Permutation(n)
		ordered := slices.Clone(random)
		slices.Sort(ordered)
		for _, impl := range []string{"random", "chain"} {
			b.Run(fmt.Sprintf("build/%s/n=%d", impl, n), func(b *testing.B) {
				values := random
				if impl == "chain" {
					values = ordered
				}
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					sinkTree = buildTree(values)
				}
				b.StopTimer()
				if sinkTree.Len() != n {
					b.Fatal("tree size")
				}
			})
		}
		randomTree, chain := buildTree(random), buildTree(ordered)
		for _, impl := range []string{"random", "chain", "binary", "linear"} {
			b.Run(fmt.Sprintf("lookup-missing/%s/n=%d", impl, n), func(b *testing.B) {
				target := n + 1
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					switch impl {
					case "random":
						sinkBool = randomTree.Contains(target)
					case "chain":
						sinkBool = chain.Contains(target)
					case "binary":
						_, sinkBool = slices.BinarySearch(ordered, target)
					case "linear":
						sinkBool = slices.Contains(ordered, target)
					}
				}
				b.StopTimer()
				if sinkBool {
					b.Fatal("missing found")
				}
			})
		}
	}
}

func BenchmarkGraph(b *testing.B) {
	for _, n := range []int{128, 1024, 4096} {
		if !selected(b, n) {
			continue
		}
		g, err := graph.New(n, true)
		if err != nil {
			b.Fatal(err)
		}
		for i := 0; i < n; i++ {
			for _, next := range []int{i + 1, i + 7} {
				if next < n {
					if err := g.AddEdge(i, next); err != nil {
						b.Fatal(err)
					}
				}
			}
		}
		for _, impl := range []string{"bfs", "dfs"} {
			b.Run(fmt.Sprintf("traverse/%s/n=%d", impl, n), func(b *testing.B) {
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					if impl == "bfs" {
						sinkInts, err = g.BFS(0)
					} else {
						sinkInts, err = g.DFS(0)
					}
				}
				b.StopTimer()
				if err != nil || len(sinkInts) != n {
					b.Fatal("graph traversal")
				}
			})
		}
	}
}

func BenchmarkMemory(b *testing.B) {
	for _, n := range []int{128, 1024, 4096} {
		if !selected(b, n) {
			continue
		}
		values := dataset.Permutation(n)
		for _, impl := range []string{"slice", "heap", "bst"} {
			b.Run(fmt.Sprintf("build/%s/n=%d", impl, n), func(b *testing.B) {
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					switch impl {
					case "slice":
						sinkInts = slices.Clone(values)
					case "heap":
						sinkHeap = heap.New(values)
					case "bst":
						sinkTree = buildTree(values)
					}
				}
			})
		}
	}
}

// Проверяем саму сопоставимость сценариев на 16 независимых входах.
func TestDrainOracle(t *testing.T) {
	for _, tc := range testutil.Cases() {
		t.Run(tc.Name, func(t *testing.T) {
			want := slices.Clone(tc.Values)
			slices.Sort(want)
			for _, impl := range []string{"heap", "linear", "sorted"} {
				if got := drain(tc.Values, impl); got != checksum(want) {
					t.Fatal(impl)
				}
			}
		})
	}
}
