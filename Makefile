# Все команды совместимы с обычным make macOS; .WAIT и b.Loop не используются.
GO ?= go
BENCHTIME ?= 50ms
BENCHCOUNT ?= 3
BENCHCPU ?= 1
BENCHSIZE ?= 0
BENCHOP ?=
BENCHVIEW ?= compact
DEMOS := 01_heap 02_priorityqueue 03_heapsort 04_bst 05_graph 06_visualizations 07_heap_topk 08_bst_delete 09_postorder 10_components 11_dfs_stack
.DEFAULT_GOAL := help
help: ## СПРАВКА | Все именованные команды
	@awk 'BEGIN {FS=":.*## "} /^[a-zA-Z0-9_-]+:.*## / {printf "%-29s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

fmt: ## ПРОВЕРКИ | Отформатировать весь Go-код
	$(GO) fmt ./...

fmt-check: ## ПРОВЕРКИ | Проверить gofmt без записи
	@files="$$(gofmt -l .)" || exit $$?; test -z "$$files" || { echo "$$files"; echo "Запустите make fmt"; exit 1; }

vet: ## ПРОВЕРКИ | Статический анализ
	$(GO) vet ./...

test: ## ПРОВЕРКИ | Все функциональные тесты
	$(GO) test ./...

test-unit: ## ПРОВЕРКИ | Unit-тесты internal
	$(GO) test ./internal/...

test-integration: ## ПРОВЕРКИ | Реальные процессы cmd
	$(GO) test ./test/integration/...

test-race: ## ПРОВЕРКИ | Тесты с race detector
	$(GO) test -race ./...

coverage: ## ПРОВЕРКИ | Покрытие statements internal
	$(GO) test ./internal/... -coverprofile=coverage.out
	$(GO) tool cover -func=coverage.out

build: ## ПРОВЕРКИ | Собрать 11 примеров и benchreport
	@mkdir -p bin
	@for name in $(DEMOS) benchreport; do $(GO) build -o "bin/$$name" "./cmd/$$name" || exit $$?; done

ci: ## ПРОВЕРКИ | Все проверки последовательно, включая benchmark smoke
	@for target in fmt-check vet test test-race coverage build bench-smoke; do $(MAKE) --no-print-directory "$$target" || exit $$?; done

run-all: ## ДЕМО | Все 11; визуализации перечисляются кратко
	@for name in $(DEMOS); do if [ "$$name" = 06_visualizations ]; then $(GO) run "./cmd/$$name" -list || exit $$?; else $(GO) run "./cmd/$$name" || exit $$?; fi; done

run-extra: ## ДОПОЛНИТЕЛЬНО | Пять полных примеров 07–11
	@for name in 07_heap_topk 08_bst_delete 09_postorder 10_components 11_dfs_stack; do $(GO) run "./cmd/$$name" || exit $$?; done

run-01_heap: ## ДЕМО | Min-heap: heapify/Push/Pop
	$(GO) run ./cmd/01_heap

run-02_priorityqueue: ## ДЕМО | Приоритет и FIFO при равенстве
	$(GO) run ./cmd/02_priorityqueue

run-03_heapsort: ## ДЕМО | Heap Sort на месте
	$(GO) run ./cmd/03_heapsort

run-04_bst: ## ДЕМО | BST и обходы, вырожденная цепочка
	$(GO) run ./cmd/04_bst

run-05_graph: ## ДЕМО | BFS/DFS и кратчайший путь
	$(GO) run ./cmd/05_graph

run-06_visualizations: ## ДЕМО | JSON шести визуализаций
	$(GO) run ./cmd/06_visualizations

run-07_heap_topk: ## ДЕМО | Top K через min-heap размера k
	$(GO) run ./cmd/07_heap_topk

run-08_bst_delete: ## ДЕМО | Delete BST: все три случая
	$(GO) run ./cmd/08_bst_delete

run-09_postorder: ## ДЕМО | Postorder против in/preorder
	$(GO) run ./cmd/09_postorder

run-10_components: ## ДЕМО | Все компоненты и изолированные вершины
	$(GO) run ./cmd/10_components

run-11_dfs_stack: ## ДЕМО | Рекурсия против явных кадров DFS
	$(GO) run ./cmd/11_dfs_stack

# Резервный шаблон для новых cmd; все поставляемые примеры перечислены выше.
run-%:
	$(GO) run ./cmd/$*

visualizations-list: ## ВИЗУАЛ | Список сцен и кадров
	$(GO) run ./cmd/06_visualizations -list

visualizations-html: ## ВИЗУАЛ | Сохранить автономный HTML в bin
	@mkdir -p bin
	@$(GO) run ./cmd/06_visualizations -html > bin/visualizations.html
	@printf "%s\n" "Создан bin/visualizations.html"

visualizations-json: ## ВИЗУАЛ | Сохранить JSON кадров в bin
	@mkdir -p bin
	@$(GO) run ./cmd/06_visualizations > bin/visualizations.json
	@printf "%s\n" "Создан bin/visualizations.json"

visualizations-check: ## ВИЗУАЛ | Сверить опубликованные HTML/JSON и финалы
	$(GO) test ./internal/demo

source-heap: ## ПОЛНЫЙ КОД | heap с комментариями
	@cat internal/heap/heap.go internal/heap/topk.go

source-priorityqueue: ## ПОЛНЫЙ КОД | priorityqueue с комментариями
	@cat internal/priorityqueue/queue.go

source-heapsort: ## ПОЛНЫЙ КОД | heapsort с комментариями
	@cat internal/heapsort/sort.go

source-bst: ## ПОЛНЫЙ КОД | bst с комментариями
	@cat internal/bst/tree.go internal/bst/delete.go internal/bst/postorder.go

source-graph: ## ПОЛНЫЙ КОД | graph с комментариями
	@cat internal/graph/graph.go internal/graph/components.go internal/graph/dfs_iterative.go

bench-help: ## БЕНЧМАРКИ | Все параметры отчётчика
	$(GO) run ./cmd/benchreport -h

bench-smoke: ## БЕНЧМАРКИ | 66 веток по одному вызову, не замер скорости
	$(GO) test ./internal/benchmark -run '^$$' -bench . -benchmem -benchtime=1x -count=1 -cpu=1

bench-heap: ## БЕНЧМАРКИ | Построение и полная выдача
	$(GO) run ./cmd/benchreport -kind heap -size $(BENCHSIZE) -op '$(BENCHOP)' -benchtime $(BENCHTIME) -count $(BENCHCOUNT) -cpu $(BENCHCPU) -view $(BENCHVIEW) -go '$(GO)'

bench-heap-raw: ## СЫРОЙ ВЫВОД | Построение и полная выдача
	@$(GO) run ./cmd/benchreport -kind heap -size $(BENCHSIZE) -op '$(BENCHOP)' -benchtime $(BENCHTIME) -count $(BENCHCOUNT) -cpu $(BENCHCPU) -view $(BENCHVIEW) -go '$(GO)' -raw

bench-sort: ## БЕНЧМАРКИ | Heap Sort и slices.Sort
	$(GO) run ./cmd/benchreport -kind sort -size $(BENCHSIZE) -op '$(BENCHOP)' -benchtime $(BENCHTIME) -count $(BENCHCOUNT) -cpu $(BENCHCPU) -view $(BENCHVIEW) -go '$(GO)'

bench-sort-raw: ## СЫРОЙ ВЫВОД | Heap Sort и slices.Sort
	@$(GO) run ./cmd/benchreport -kind sort -size $(BENCHSIZE) -op '$(BENCHOP)' -benchtime $(BENCHTIME) -count $(BENCHCOUNT) -cpu $(BENCHCPU) -view $(BENCHVIEW) -go '$(GO)' -raw

bench-bst: ## БЕНЧМАРКИ | Построение и поиск BST
	$(GO) run ./cmd/benchreport -kind bst -size $(BENCHSIZE) -op '$(BENCHOP)' -benchtime $(BENCHTIME) -count $(BENCHCOUNT) -cpu $(BENCHCPU) -view $(BENCHVIEW) -go '$(GO)'

bench-bst-raw: ## СЫРОЙ ВЫВОД | Построение и поиск BST
	@$(GO) run ./cmd/benchreport -kind bst -size $(BENCHSIZE) -op '$(BENCHOP)' -benchtime $(BENCHTIME) -count $(BENCHCOUNT) -cpu $(BENCHCPU) -view $(BENCHVIEW) -go '$(GO)' -raw

bench-graph: ## БЕНЧМАРКИ | BFS/DFS одного графа
	$(GO) run ./cmd/benchreport -kind graph -size $(BENCHSIZE) -op '$(BENCHOP)' -benchtime $(BENCHTIME) -count $(BENCHCOUNT) -cpu $(BENCHCPU) -view $(BENCHVIEW) -go '$(GO)'

bench-graph-raw: ## СЫРОЙ ВЫВОД | BFS/DFS одного графа
	@$(GO) run ./cmd/benchreport -kind graph -size $(BENCHSIZE) -op '$(BENCHOP)' -benchtime $(BENCHTIME) -count $(BENCHCOUNT) -cpu $(BENCHCPU) -view $(BENCHVIEW) -go '$(GO)' -raw

bench-memory: ## БЕНЧМАРКИ | Выделения при построении
	$(GO) run ./cmd/benchreport -kind memory -size $(BENCHSIZE) -op '$(BENCHOP)' -benchtime $(BENCHTIME) -count $(BENCHCOUNT) -cpu $(BENCHCPU) -view $(BENCHVIEW) -go '$(GO)'

bench-memory-raw: ## СЫРОЙ ВЫВОД | Выделения при построении
	@$(GO) run ./cmd/benchreport -kind memory -size $(BENCHSIZE) -op '$(BENCHOP)' -benchtime $(BENCHTIME) -count $(BENCHCOUNT) -cpu $(BENCHCPU) -view $(BENCHVIEW) -go '$(GO)' -raw

bench-all: ## БЕНЧМАРКИ | Пять групп строго последовательно, в том числе с -j
	@for target in bench-heap bench-sort bench-bst bench-graph bench-memory; do $(MAKE) --no-print-directory "$$target" || exit $$?; done

.PHONY: help fmt fmt-check vet test test-unit test-integration test-race coverage build ci run-all run-extra run-01_heap run-02_priorityqueue run-03_heapsort run-04_bst run-05_graph run-06_visualizations run-07_heap_topk run-08_bst_delete run-09_postorder run-10_components run-11_dfs_stack visualizations-list visualizations-html visualizations-json visualizations-check source-heap source-priorityqueue source-heapsort source-bst source-graph bench-help bench-smoke bench-heap bench-heap-raw bench-sort bench-sort-raw bench-bst bench-bst-raw bench-graph bench-graph-raw bench-memory bench-memory-raw bench-all
