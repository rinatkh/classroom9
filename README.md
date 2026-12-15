# Классная работа 9 — Heap, деревья и графы

Продолжение занятий 7–8. **Go 1.22, только стандартная библиотека.** Репозиторий содержит полные реализации, комментарии, tests и исполняемые примеры. Лекция даёт обзор за 90 минут; пять дополнительных примеров оставлены для спокойного самостоятельного разбора. Список задач homework остаётся прежним.

## Все примеры и весь код

| Пример | Полная реализация | Команда |
|---|---|---|
| Min-heap, heapify, Push/Pop | internal/heap/heap.go | make run-01_heap |
| Priority Queue, stable tie | internal/priorityqueue/queue.go | make run-02_priorityqueue |
| Heap Sort и max-sift-down | internal/heapsort/sort.go | make run-03_heapsort |
| BST, Height и три обхода | internal/bst/tree.go | make run-04_bst |
| BFS/DFS, shortest path | internal/graph/graph.go | make run-05_graph |
| Шесть локальных визуализаций | internal/demo | make run-06_visualizations |
| **Доп. Top K** | internal/heap/topk.go | make run-07_heap_topk |
| **Доп. Delete BST** | internal/bst/delete.go | make run-08_bst_delete |
| **Доп. Postorder** | internal/bst/postorder.go | make run-09_postorder |
| **Доп. Компоненты** | internal/graph/components.go | make run-10_components |
| **Доп. Явные кадры DFS** | internal/graph/dfs_iterative.go | make run-11_dfs_stack |

```sh
make help
make run-all
make run-extra
make source-heap
make source-bst
make source-graph
make ci
```

**[Полный справочник алгоритмов с ожидаемым выводом](docs/algorithm-reference.md)** · **[Все Make-команды и параметры](docs/make-commands.md)**. Именованные run-команды теперь видны прямо в help. run-all показывает все 11 примеров; для визуализатора выводит краткий список сцен. Полные HTML/JSON сохраняются через visualizations-html/json.

В core-пакетах нет отладочного вывода. Printf в cmd — намеренная демонстрация фактического результата. Структуры рассчитаны на последовательное использование; нулевые Min/Queue/Tree готовы к работе. Пакеты с backend, SQL, authentication и папки before не добавляются.

## Как читать

Сначала [контракты, сложность и память](docs/structures.md), затем схема в [локальном просмотрщике](docs/visualizations.html), соответствующий метод Go и tests. После изменения контейнер с общим массивом/указателями не копируйте по значению. New heap копирует вход, Values и Neighbors возвращают независимые снимки.

- [Полные алгоритмы и пять дополнений](docs/algorithm-reference.md).
- [Полный каталог Make-команд](docs/make-commands.md).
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
