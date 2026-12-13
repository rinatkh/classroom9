Go: go version go1.22.12 linux/amd64; benchtime=50ms; -count=3; вид=compact.
# Структуры данных — реальные benchmark-измерения
Медианы запусков, min/max времени. Среднее отдельно в CSV. b.N — повторы тела внутри одного запуска; k — число запусков.

## BenchmarkGraph/traverse, n=128, GOMAXPROCS=1
1 op: Обойти граф из 128 вершин.
Один sparse directed граф: рёбра i→i+1 и i→i+7, все достижимы от 0. Построение исключено. Порядки BFS/DFS различаются.
Окружение: linux/amd64, AMD EPYC 9V74 80-Core Processor.
| Реализация | Медиана / op | Min / op | Max / op | B/op      | allocs/op | k   |
| ---------- | ------------ | -------- | -------- | --------- | --------- | --- |
| bfs        | 785.3 ns     | 760.4 ns | 792.2 ns | 2.117 KiB | 9         | 3   |
| dfs        | 1.333 µs     | 1.333 µs | 1.373 µs | 2.117 KiB | 9         | 3   |

## BenchmarkGraph/traverse, n=1024, GOMAXPROCS=1
1 op: Обойти граф из 1024 вершин.
Один sparse directed граф: рёбра i→i+1 и i→i+7, все достижимы от 0. Построение исключено. Порядки BFS/DFS различаются.
Окружение: linux/amd64, AMD EPYC 9V74 80-Core Processor.
| Реализация | Медиана / op | Min / op | Max / op | B/op      | allocs/op | k   |
| ---------- | ------------ | -------- | -------- | --------- | --------- | --- |
| bfs        | 7.829 µs     | 6.166 µs | 8.638 µs | 25.62 KiB | 13        | 3   |
| dfs        | 12.28 µs     | 11.83 µs | 13.09 µs | 25.62 KiB | 13        | 3   |

## BenchmarkGraph/traverse, n=4096, GOMAXPROCS=1
1 op: Обойти граф из 4096 вершин.
Один sparse directed граф: рёбра i→i+1 и i→i+7, все достижимы от 0. Построение исключено. Порядки BFS/DFS различаются.
Окружение: linux/amd64, AMD EPYC 9V74 80-Core Processor.
| Реализация | Медиана / op | Min / op | Max / op | B/op      | allocs/op | k   |
| ---------- | ------------ | -------- | -------- | --------- | --------- | --- |
| bfs        | 34.37 µs     | 32.28 µs | 38.62 µs | 129.2 KiB | 17        | 3   |
| dfs        | 62.91 µs     | 61.8 µs  | 65.94 µs | 129.2 KiB | 17        | 3   |

B/op — выделения за op, а не весь удерживаемый heap. Heap как структура данных и Go heap — разные понятия. Benchmark не доказывает Big O.
