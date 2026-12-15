# Матрица тестов

На каждую ключевую алгоритмическую функцию предусмотрено не менее десяти именованных сценариев; несколько методов одного контейнера проверяются одним lifecycle subtest. Имена и реальные проверки находятся в *_test.go. Сценарии не сводятся к повтору одной и той же операции с разным названием.

| Пакет | Набор / сценариев | Что проверяется |
|---|---|---|
| heap | 16 Array lifecycle + 12 interleaved | New/копия, Values/копия, Len/Peek/Push/Pop, parent ≤ child после каждого изменения, oracle |
| priorityqueue | 16 priority fixtures + 12 tie/interleave | Len, Peek, Enqueue/Dequeue, stable tie, повторное использование, очистка строк |
| heapsort | 16 массивов + 12 больших размеров | nil, empty, tiny, duplicates, extremes, in-place, slices.Sort oracle |
| bst | 16 insert/search + 12 форм дерева | Уникальность, Len/Root, Contains, global ordering, Height, InOrder/PreOrder/LevelOrder |
| graph | 12 топологий, 12 invalid endpoint pairs, 12 размеров | New, Len, AddEdge, Neighbors-copy, направление, петли/цикл/общий потомок, BFS/DFS, shortest path |
| dataset | 12 граничных размеров | Seed, независимость, диапазон/размер, permutation |
| demo | 6 финалов и 25 отдельных кадров | Финалы против настоящего API, допустимые индексы, пояснения, встроенный JSON |
| benchmark | 16 независимых входов drain-oracle | Все три стратегии дают один поток |
| benchreport | Каталог имён, 12 bad names, 12 bad logs, 12 статистик | Полнота raw, медиана/среднее, CSV, несмешивание контракта |
| integration | 22 табличных сценария + несовместимые флаги | Все 11 cmd, JSON/HTML/список сцен, ошибки запуска |

```sh
go test ./...
go test -race ./...
go vet ./...
go test ./internal/heap -run TestHeapLifecycle -v
make coverage
```

Coverage измеряет statements, а не качество доказательства. Большой процент не заменяет тесты инвариантов, ошибки входа и независимый oracle. Benchmark smoke отдельно проверяет все 66 измеряемых веток.

## Дополнения после аудита кода

| Операция | Именованные сценарии | Основные свойства |
|---|---|---|
| TopK | 16 | Пределы k, повторы, int extremes, неизменность входа/независимость результата, oracle slices.Sort |
| Tree.Delete | 15 + отдельный successor-link | Лист/один/два ребёнка, root, отсутствующий/повтор, преемник с правой ветвью, global ordering/size/повторное использование |
| PostOrder | 12 форм | Ручной ожидаемый порядок, общий binary tree, nil/цепочки, отсутствие изменения узлов |
| ConnectedComponents | 14 | Изолированные, пустой, циклы/дубликаты, порядок, independent result, directed rejection |
| DFSIterative | 12 топологий + 12 ошибок + цепочка 5000 | Тот же порядок, что у рекурсии, циклы/общие пути, отдельный frame, неизменность графа |

Поставляемые cmd проверяются также тестами реальных процессов. Все прежние tests сохранены. Пояснения алгоритмов: [algorithm-reference.md](algorithm-reference.md).
