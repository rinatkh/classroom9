# Каталог Make-команд

Команды выполняются из корня проекта с Go 1.22 и make. `make help` показывает все поставляемые именованные цели, в том числе конкретные run/test, которые раньше были скрыты шаблонами. Шаблон run-% остаётся резервом для новых cmd; это не отдельный поставляемый пример.

| Команда | Назначение |
|---|---|
| `make help` | СПРАВКА — Все именованные команды |
| `make fmt` | ПРОВЕРКИ — Отформатировать весь Go-код |
| `make fmt-check` | ПРОВЕРКИ — Проверить gofmt без записи |
| `make vet` | ПРОВЕРКИ — Статический анализ |
| `make test` | ПРОВЕРКИ — Все функциональные тесты |
| `make test-unit` | ПРОВЕРКИ — Unit-тесты internal |
| `make test-integration` | ПРОВЕРКИ — Реальные процессы cmd |
| `make test-race` | ПРОВЕРКИ — Тесты с race detector |
| `make coverage` | ПРОВЕРКИ — Покрытие statements internal |
| `make build` | ПРОВЕРКИ — Собрать 11 примеров и benchreport |
| `make ci` | ПРОВЕРКИ — Все проверки последовательно, включая benchmark smoke |
| `make run-all` | ДЕМО — Все 11; визуализации перечисляются кратко |
| `make run-extra` | ДОПОЛНИТЕЛЬНО — Пять полных примеров 07–11 |
| `make run-01_heap` | ДЕМО — Min-heap: heapify/Push/Pop |
| `make run-02_priorityqueue` | ДЕМО — Приоритет и FIFO при равенстве |
| `make run-03_heapsort` | ДЕМО — Heap Sort на месте |
| `make run-04_bst` | ДЕМО — BST и обходы, вырожденная цепочка |
| `make run-05_graph` | ДЕМО — BFS/DFS и кратчайший путь |
| `make run-06_visualizations` | ДЕМО — JSON шести визуализаций |
| `make run-07_heap_topk` | ДЕМО — Top K через min-heap размера k |
| `make run-08_bst_delete` | ДЕМО — Delete BST: все три случая |
| `make run-09_postorder` | ДЕМО — Postorder против in/preorder |
| `make run-10_components` | ДЕМО — Все компоненты и изолированные вершины |
| `make run-11_dfs_stack` | ДЕМО — Рекурсия против явных кадров DFS |
| `make visualizations-list` | ВИЗУАЛ — Список сцен и кадров |
| `make visualizations-html` | ВИЗУАЛ — Сохранить автономный HTML в bin |
| `make visualizations-json` | ВИЗУАЛ — Сохранить JSON кадров в bin |
| `make visualizations-check` | ВИЗУАЛ — Сверить опубликованные HTML/JSON и финалы |
| `make source-heap` | ПОЛНЫЙ КОД — heap с комментариями |
| `make source-priorityqueue` | ПОЛНЫЙ КОД — priorityqueue с комментариями |
| `make source-heapsort` | ПОЛНЫЙ КОД — heapsort с комментариями |
| `make source-bst` | ПОЛНЫЙ КОД — bst с комментариями |
| `make source-graph` | ПОЛНЫЙ КОД — graph с комментариями |
| `make bench-help` | БЕНЧМАРКИ — Все параметры отчётчика |
| `make bench-smoke` | БЕНЧМАРКИ — 66 веток по одному вызову, не замер скорости |
| `make bench-heap` | БЕНЧМАРКИ — Построение и полная выдача |
| `make bench-heap-raw` | СЫРОЙ ВЫВОД — Построение и полная выдача |
| `make bench-sort` | БЕНЧМАРКИ — Heap Sort и slices.Sort |
| `make bench-sort-raw` | СЫРОЙ ВЫВОД — Heap Sort и slices.Sort |
| `make bench-bst` | БЕНЧМАРКИ — Построение и поиск BST |
| `make bench-bst-raw` | СЫРОЙ ВЫВОД — Построение и поиск BST |
| `make bench-graph` | БЕНЧМАРКИ — BFS/DFS одного графа |
| `make bench-graph-raw` | СЫРОЙ ВЫВОД — BFS/DFS одного графа |
| `make bench-memory` | БЕНЧМАРКИ — Выделения при построении |
| `make bench-memory-raw` | СЫРОЙ ВЫВОД — Выделения при построении |
| `make bench-all` | БЕНЧМАРКИ — Пять групп строго последовательно, в том числе с -j |

## Полный код и демонстрации

`source-*` выводит исходники со всеми комментариями; `run-*` действительно запускает программу. Все 11 cmd также собираются через build и выполняются через run-all. Для 06 run-all использует -list и показывает названия сцен; полный JSON доступен отдельной командой run-06_visualizations. Пять дополнений можно выполнить отдельно через run-extra. Сценарии и ожидаемый вывод: [algorithm-reference.md](algorithm-reference.md).

visualizations-html/json записывают результат в bin, не переписывая опубликованные docs-файлы. visualizations-check сверяет исходные снимки с опубликованными HTML/JSON и финалы с Go-алгоритмами. В браузере HTML открывают обычным способом; эта Make-команда сама браузер не запускает.

## Параметры benchmark

| Переменная | По умолчанию | Значение |
|---|---|---|
| GO | go | Исполняемый файл Go, например /usr/local/go/bin/go; также передаётся дочернему отчётчику |
| BENCHTIME | 50ms | Длительность каждого сценария; 1x — техническая проверка одного вызова |
| BENCHCOUNT | 3 | Повторения каждого сценария |
| BENCHCPU | 1 | Значения GOMAXPROCS; например 1 или 1,2 |
| BENCHSIZE | 0 | 0 — все размеры; heap/bst/graph/memory: 128,1024,4096; sort: 100,1000,10000 |
| BENCHOP | пусто | Все операции группы; непустое имя фильтрует одну операцию |
| BENCHVIEW | compact | compact либо full; меняет представление отчёта, не алгоритм |

Операции heap: build, build-reverse, drain; sort: clone-sort, sort-only; bst: build, lookup-missing; graph: traverse; memory: build. Неизвестные имя/размер отклоняются, новый сценарий автоматически не создаётся.

```sh
make bench-heap BENCHSIZE=1024 BENCHOP=drain
make bench-sort BENCHSIZE=10000 BENCHOP=clone-sort BENCHVIEW=full
make bench-all BENCHTIME=100ms BENCHCOUNT=5
make -j4 bench-all BENCHTIME=1x BENCHCOUNT=1
make bench-heap-raw BENCHSIZE=128 BENCHOP=drain > heap.raw.txt
```

bench-all запускает группы последовательными рекурсивными make, включая вызов с -j. Это не позволяет группам этого агрегата одновременно измерять друг друга. Последний пример запускается из корня проекта: команда Make скрыта, stdout содержит testing.B, а путь сохранения приходит в stderr. Табличные и raw-команды сохраняют raw.txt, summary.csv, report.md, environment.json в новом bin/benchmarks/<group>-…/.

Одна op подписана в отчёте: build/drain и один lookup имеют разные контракты. B/op — выделения, не полный удерживаемый heap. 1x и bench-smoke проверяют исполнение, но не дают устойчивого сравнения быстродействия. Исторические результаты 11 декабря сохраняются без повторного приписывания новых времён.

## Проверки

fmt меняет форматирование, fmt-check только читает. vet ищет статические ошибки, test проверяет функциональные контракты, test-race дополнительно наблюдает гонки исполняемых путей. Race detector не превращает контейнеры в потокобезопасные. coverage измеряет statements и не заменяет инварианты.

ci выполняет свои этапы последовательно и останавливается на первой ошибке. build собирает программы; run-all исполняет их отдельно. Для подробного Go-вывода можно выполнить `go test ./internal/heap -run TestTopK -v`.
