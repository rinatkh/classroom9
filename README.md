# Классная работа 9 — Heap, деревья и графы

Завершаем алгоритмический блок занятий 7–9. Используем слайс (срез), указатели, стек/FIFO из занятия 8 для приоритетов, иерархий и обходов. **Go 1.22, стандартная библиотека**, самостоятельный модуль. Backend-приложения, PostgreSQL и папок before здесь нет.

## Структура и запуск

| Тема | Код | Команда |
|---|---|---|
| Binary min-heap, heapify, Push/Pop | internal/heap | make run-01_heap |
| Priority Queue и container/heap | internal/priorityqueue | make run-02_priorityqueue |
| Самостоятельный Heap Sort | internal/heapsort | make run-03_heapsort |
| BST, высота, inorder/preorder/BFS | internal/bst | make run-04_bst |
| Граф, visited, BFS/DFS, кратчайший путь | internal/graph | make run-05_graph |
| Шесть пошаговых сцен | internal/demo | make run-06_visualizations |
| Реальные измерения и отчёты | internal/benchmark, internal/benchreport | make bench-all |

```sh
make help
make run-all
make ci
make bench-heap
make bench-sort
make bench-bst
make bench-graph
make bench-memory
make bench-all BENCHTIME=100ms BENCHCOUNT=5 BENCHCPU=1
```

Демонстрации печатают фактические результаты. Внутри измеряемых алгоритмов и benchmark нет отладочного Println. Структуры рассчитаны на последовательное использование. Общий доступ горутин требует синхронизации из занятия 6. Нулевые Min, Queue и Tree готовы к работе; Graph создаётся через New.

## Как читать

Сначала [контракты, сложность и память](docs/structures.md), затем схема в [локальном просмотрщике](docs/visualizations.html), соответствующий метод Go и tests. После изменения контейнер с общим массивом/указателями не копируйте по значению. New heap копирует вход, Values и Neighbors возвращают независимые снимки.

- [Сценарий на 90 минут](docs/live-coding-script.md).
- [Преемственность 7 → 8 → 9 → 10](docs/continuity.md).
- [Шаги визуализаций и команды](docs/visualizations.md), [JSON сцен](docs/visualizations-data.json).
- [Методика benchmark](docs/benchmark-guide.md), [измеренные результаты](docs/benchmarks/README.md).
- [Матрица именованных тестов](docs/test-matrix.md).
- [Частые ошибки](docs/bad-examples.md), [вопросы для собеседования](docs/interview.md).
- [CI в GitHub Actions](docs/ci.md).

Heapify O(n), отдельный Push при росте слайса может быть O(n). BST не балансируется: поиск O(h+1), у цепочки O(n). Classroom Height считает рёбра (nil=-1, лист=0). Дополнительная память и память возвращаемого результата учитываются раздельно. Graph ShortestPath минимизирует число рёбер при равной стоимости переходов.

## Benchmark

```sh
make bench-heap BENCHSIZE=1024 BENCHOP=drain
make bench-heap BENCHSIZE=4096 BENCHOP=build-reverse
make bench-sort BENCHSIZE=10000 BENCHOP=sort-only
make bench-bst BENCHSIZE=1024 BENCHOP=lookup-missing
make bench-smoke
```

Размеры heap/BST/graph/memory: 128, 1024, 4096. Sort: 100, 1000, 10000. BENCHSIZE=0 означает все имеющиеся размеры; неизвестный размер не генерирует новую матрицу. По умолчанию 50ms × 3, CPU=1. Одна op подписана в отчёте. Reporter печатает медиану, min/max времени, B/op, allocs/op; среднее также есть в CSV. raw.txt, summary.csv, report.md, environment.json сохраняются в новом `bin/benchmarks/<group>-…/`. Незавершённый или повреждённый лог не получает успешный отчёт. `benchtime=1x` проверяет ветки, не скорость. B/op — выделенные байты за op, не весь удерживаемый heap.

Презентация и корневые дополнительные материалы передаются в комплекте урока; этот репозиторий и его workflow работают самостоятельно.
