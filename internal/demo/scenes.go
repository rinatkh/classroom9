// Package demo хранит небольшие учебные сценарии шагов. Это снимки одного
// примера, не параллельная реализация алгоритмов. Финал сверяется с настоящим API.
package demo

import (
	_ "embed"
	"encoding/json"
	"strings"
)

// Frame — снимок конкретного примера, не ещё одна реализация алгоритма.
// Values задаёт узлы/массив, Active — подсвеченные индексы, HeapSize — исключающую
// границу активного heap. У графа Order — посещённые, Frontier — FIFO или стек DFS.
type Frame struct {
	Title                   string
	Values                  []int
	Active, Order, Frontier []int
	HeapSize                int
	Note                    string
}

// Scene объединяет шаги одной демонстрации. Edges содержит пары индексов Values.
type Scene struct {
	ID, Title, Kind string
	Edges           [][2]int
	Frames          []Frame
}

// Scenes возвращает шесть небольших сценариев с пояснениями.
// Их финалы сверяют тесты с реальными heap, BST и Graph; вычисления лежат в тех пакетах.
func Scenes() []Scene {
	return []Scene{
		{ID: "push", Title: "Heap Push(0): один уровень за шаг", Kind: "heap", Frames: []Frame{
			{Title: "До Push", Values: []int{1, 3, 4, 9, 7}, Active: []int{0}, HeapSize: 5, Note: "Родитель ≤ дети. Внутри уровней порядок может различаться."},
			{Title: "append(0)", Values: []int{1, 3, 4, 9, 7, 0}, Active: []int{5, 2}, HeapSize: 6, Note: "Новый лист i=5. parent=(5−1)/2=2. Сравниваем 0 и 4."},
			{Title: "Обмен с parent=2", Values: []int{1, 3, 0, 9, 7, 4}, Active: []int{2, 0}, HeapSize: 6, Note: "Теперь i=2. parent=(2−1)/2=0. Сравниваем 0 и 1."},
			{Title: "Новый минимум в корне", Values: []int{0, 3, 1, 9, 7, 4}, Active: []int{0}, HeapSize: 6, Note: "i=0, родителя больше нет. Инвариант восстановлен."},
		}},
		{ID: "pop", Title: "Heap Pop: меньший ребёнок поднимается", Kind: "heap", Frames: []Frame{
			{Title: "Сохранили минимум 0", Values: []int{0, 3, 1, 9, 7, 4}, Active: []int{0, 5}, HeapSize: 6, Note: "Первое значение нужно вернуть. Последний лист занимает корень."},
			{Title: "Убрали последний слот", Values: []int{4, 3, 1, 9, 7}, Active: []int{0, 1, 2}, HeapSize: 5, Note: "Меньший ребёнок 1 имеет индекс 2. Выбираем среди обоих детей."},
			{Title: "Обмен 4 и 1", Values: []int{1, 3, 4, 9, 7}, Active: []int{2}, HeapSize: 5, Note: "У i=2 нет детей. Вернули 0, длина уменьшилась на один."},
		}},
		{ID: "sort", Title: "Heap Sort: граница heap уменьшается", Kind: "heap", Frames: []Frame{
			{Title: "Построили max-heap", Values: []int{4, 2, 3, 1}, Active: []int{0}, HeapSize: 4, Note: "Вход [4,1,3,2]. Массив heap содержит максимум в корне."},
			{Title: "Максимум 4 за границей", Values: []int{3, 2, 1, 4}, Active: []int{3}, HeapSize: 3, Note: "После обмена восстановили max-heap только на индексах [0,3)."},
			{Title: "Максимум 3 за границей", Values: []int{2, 1, 3, 4}, Active: []int{2, 3}, HeapSize: 2, Note: "Уже отсортированный хвост больше не участвует в down."},
			{Title: "Готово", Values: []int{1, 2, 3, 4}, Active: []int{0, 1, 2, 3}, HeapSize: 1, Note: "Граница убывает, поэтому алгоритм завершается."},
		}},
		{ID: "bst", Title: "BST: поиск 6 по одной ветви", Kind: "tree", Edges: [][2]int{{0, 1}, {0, 2}, {1, 3}, {1, 4}, {2, 5}, {2, 6}}, Frames: []Frame{
			{Title: "6 < 8, идём влево", Values: []int{8, 3, 10, 1, 6, 9, 14}, Active: []int{0}, Note: "Правую ветвь можно отбросить по BST-инварианту."},
			{Title: "6 > 3, идём вправо", Values: []int{8, 3, 10, 1, 6, 9, 14}, Active: []int{1}, Note: "Высота определяет число проверенных узлов."},
			{Title: "Нашли 6", Values: []int{8, 3, 10, 1, 6, 9, 14}, Active: []int{4}, Note: "Сравнение значений завершает поиск. Для отсутствующего значения дошли бы до nil."},
		}},
		{ID: "bfs", Title: "Graph BFS: FIFO и visited", Kind: "graph", Edges: [][2]int{{0, 1}, {0, 2}, {1, 3}, {2, 3}, {3, 4}}, Frames: []Frame{
			{Title: "Старт", Values: []int{0, 1, 2, 3, 4, 5}, Active: []int{0}, Frontier: []int{0}, Note: "seen[0]=true сразу при постановке. Вершина 5 изолирована."},
			{Title: "Обработали 0", Values: []int{0, 1, 2, 3, 4, 5}, Order: []int{0}, Frontier: []int{1, 2}, Active: []int{1, 2}, Note: "Добавили 1 и 2. Обе помечены до извлечения."},
			{Title: "Обработали 1", Values: []int{0, 1, 2, 3, 4, 5}, Order: []int{0, 1}, Frontier: []int{2, 3}, Active: []int{3}, Note: "Добавили 3 через 1 и сразу пометили."},
			{Title: "Обработали 2", Values: []int{0, 1, 2, 3, 4, 5}, Order: []int{0, 1, 2}, Frontier: []int{3}, Active: []int{3}, Note: "3 уже seen: второй путь не добавляет копию в очередь."},
			{Title: "Обработали 3", Values: []int{0, 1, 2, 3, 4, 5}, Order: []int{0, 1, 2, 3}, Frontier: []int{4}, Active: []int{4}, Note: "Переход к следующему уровню: добавили 4."},
			{Title: "Финиш", Values: []int{0, 1, 2, 3, 4, 5}, Order: []int{0, 1, 2, 3, 4}, Frontier: []int{}, Note: "Очередь пуста. 5 осталась недостижимой от 0."},
		}},
		{ID: "dfs", Title: "Graph DFS: глубина и возврат", Kind: "graph", Edges: [][2]int{{0, 1}, {0, 2}, {1, 3}, {2, 3}, {3, 4}}, Frames: []Frame{
			{Title: "Начало", Values: []int{0, 1, 2, 3, 4, 5}, Order: []int{0}, Frontier: []int{0}, Active: []int{0}, Note: "Frontier здесь означает стек вызовов, а не FIFO."},
			{Title: "Углубились в 1", Values: []int{0, 1, 2, 3, 4, 5}, Order: []int{0, 1}, Frontier: []int{0, 1}, Active: []int{1}, Note: "Первая ещё не посещённая смежная вершина."},
			{Title: "Углубились в 3", Values: []int{0, 1, 2, 3, 4, 5}, Order: []int{0, 1, 3}, Frontier: []int{0, 1, 3}, Active: []int{3}, Note: "У 3 первым соседом 1 уже seen, следующий 2."},
			{Title: "Вызов для 2 и возврат", Values: []int{0, 1, 2, 3, 4, 5}, Order: []int{0, 1, 3, 2}, Frontier: []int{0, 1, 3}, Active: []int{2}, Note: "Соседи 0 и 3 уже seen. Вернулись к вызову visit(3)."},
			{Title: "Последняя достижимая 4", Values: []int{0, 1, 2, 3, 4, 5}, Order: []int{0, 1, 3, 2, 4}, Frontier: []int{}, Active: []int{4}, Note: "После возвратов все соседи старта обработаны. Порядок зависит от AddEdge."},
		}},
	}
}

//go:embed viewer.html
var viewer string

// HTML встраивает JSON снимков в автономный просмотрщик, который работает без сети.
// encoding/json экранирует символы HTML в строках; шаблон заменяется ровно в одном месте.
// Подготовка и сериализация сцен не должны попадать в benchmark алгоритмов.
func HTML() ([]byte, error) {
	data, err := json.Marshal(Scenes())
	if err != nil {
		return nil, err
	}
	return []byte(strings.Replace(viewer, "{{TRACE_DATA}}", string(data), 1)), nil
}
