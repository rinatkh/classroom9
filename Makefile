GO ?= go
BENCHTIME ?= 50ms
BENCHCOUNT ?= 3
BENCHCPU ?= 1
BENCHSIZE ?= 0
BENCHOP ?=
.DEFAULT_GOAL := help
.PHONY: help fmt fmt-check vet test test-unit test-integration test-race coverage build run-all ci bench-smoke bench-all bench-heap bench-sort bench-bst bench-graph bench-memory
help: ## Показать команды
	@awk 'BEGIN {FS=":.*## "} /^[a-zA-Z0-9_-]+:.*## / {printf "%-24s %s\n", $$1, $$2}' $(MAKEFILE_LIST)
fmt: ## Отформатировать Go
	@$(GO) fmt ./...
fmt-check: ## Проверить gofmt без изменения исходников
	@files="$$(gofmt -l .)" || exit $$?; test -z "$$files" || { echo "$$files"; echo 'Запустите make fmt'; exit 1; }
vet: ## Статическая проверка
	$(GO) vet ./...
test: ## Все функциональные тесты
	$(GO) test ./...
test-unit: ## Unit-тесты
	$(GO) test ./internal/...
test-integration: ## Проверка запуска cmd
	$(GO) test ./test/integration/...
test-race: ## Race detector
	$(GO) test -race ./...
coverage: ## Statements coverage internal, без benchmark
	$(GO) test ./internal/... -coverprofile=coverage.out
	$(GO) tool cover -func=coverage.out
build: ## Собрать все cmd
	@mkdir -p bin
	@for name in 01_heap 02_priorityqueue 03_heapsort 04_bst 05_graph 06_visualizations benchreport; do $(GO) build -o bin/$$name ./cmd/$$name || exit 1; done
run-all: ## Запустить учебные примеры
	@for name in 01_heap 02_priorityqueue 03_heapsort 04_bst 05_graph; do $(GO) run ./cmd/$$name || exit 1; done
run-%: ## Запустить cmd, например make run-01_heap
	$(GO) run ./cmd/$*
ci: fmt-check vet test test-race coverage build bench-smoke ## Полная локальная проверка
bench-smoke: ## Один вызов всех сценариев, без выводов о скорости
	$(GO) test ./internal/benchmark -run '^$$' -bench . -benchmem -benchtime=1x -count=1 -cpu=1
bench-heap: ## Heap build и полная выдача минимумов
	$(GO) run ./cmd/benchreport -kind heap -size $(BENCHSIZE) -op '$(BENCHOP)' -benchtime $(BENCHTIME) -count $(BENCHCOUNT) -cpu $(BENCHCPU)
bench-sort: ## Heap Sort против slices.Sort
	$(GO) run ./cmd/benchreport -kind sort -size $(BENCHSIZE) -op '$(BENCHOP)' -benchtime $(BENCHTIME) -count $(BENCHCOUNT) -cpu $(BENCHCPU)
bench-bst: ## Несбалансированное BST и бинарный поиск
	$(GO) run ./cmd/benchreport -kind bst -size $(BENCHSIZE) -op '$(BENCHOP)' -benchtime $(BENCHTIME) -count $(BENCHCOUNT) -cpu $(BENCHCPU)
bench-graph: ## Обходы одного графа
	$(GO) run ./cmd/benchreport -kind graph -size $(BENCHSIZE) -op '$(BENCHOP)' -benchtime $(BENCHTIME) -count $(BENCHCOUNT) -cpu $(BENCHCPU)
bench-memory: ## Память при построении структур, allocation/op
	$(GO) run ./cmd/benchreport -kind memory -size $(BENCHSIZE) -op '$(BENCHOP)' -benchtime $(BENCHTIME) -count $(BENCHCOUNT) -cpu $(BENCHCPU)
bench-all: bench-heap bench-sort bench-bst bench-graph bench-memory ## Все группы с таблицами и CSV
