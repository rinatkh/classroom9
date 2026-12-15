// Package bst показывает несбалансированное двоичное дерево поиска.
// Значения уникальны: слева строго меньше, справа строго больше.
package bst

// Node — один узел. Left/Right ссылаются на узлы, а не на индексы слайса.
// Для всех обходов вход — конечное дерево без циклов и общих потомков.
type Node struct {
	Value       int
	Left, Right *Node
}

// Tree хранит уникальные ключи и размер; нулевое значение — пустое дерево.
// Автоматической балансировки нет. После изменения Tree не копируют по значению.
type Tree struct {
	root *Node
	size int
}

// Len за O(1) возвращает число узлов, не высоту и не количество ссылок.
func (t *Tree) Len() int { return t.size }

// Root даёт ссылку для чтения и изучения обходов за O(1), без копии дерева.
// Самостоятельно менять Value/Left/Right нельзя: это нарушит порядок и size.
// После Delete прежняя ссылка на узел не обязана обозначать прежний ключ.
func (t *Tree) Root() *Node { return t.root }

// Insert игнорирует повтор. Поиск O(h+1), один новый узел O(1) памяти.
// У отсортированного входа высота h=n-1, серия вставок может стоить O(n²).
func (t *Tree) Insert(value int) bool {
	// link имеет тип **Node: это адрес поля, которое нужно будет изменить.
	// node=*link был бы только значением ссылки; её локальная замена не меняет поле Tree.
	link := &t.root
	for *link != nil {
		if value == (*link).Value {
			return false
		}
		if value < (*link).Value {
			link = &(*link).Left
		} else {
			link = &(*link).Right
		}
	}
	// Нашли nil-связь: создаём один лист. Порядок всех предков уже проверен поиском.
	*link = &Node{Value: value}
	t.size++
	return true
}

// Contains выбирает одну ветвь за сравнение. O(h+1) времени, O(1) памяти.
// nil завершает поиск отсутствующего ключа; пустое дерево сразу даёт false.
func (t *Tree) Contains(value int) bool {
	for node := t.root; node != nil; {
		if value == node.Value {
			return true
		}
		if value < node.Value {
			node = node.Left
		} else {
			node = node.Right
		}
	}
	return false
}

// Height считает РЁБРА: пустое дерево -1, один узел 0. Время O(n), стек O(h+1).
func Height(root *Node) int {
	if root == nil {
		return -1
	}
	// Возврат -1 для nil превращает высоту листа в 1+max(-1,-1)=0.
	return 1 + max(Height(root.Left), Height(root.Right))
}

// InOrder возвращает sorted значения именно BST. Для общего binary tree это
// только порядок left/root/right. Результат O(n), стек рекурсии O(h+1).
func InOrder(root *Node) []int {
	values := []int{}
	var visit func(*Node)
	visit = func(node *Node) {
		if node == nil {
			return
		}
		// Добавление значения стоит МЕЖДУ рекурсивными вызовами: Left, Root, Right.
		visit(node.Left)
		values = append(values, node.Value)
		visit(node.Right)
	}
	visit(root)
	return values
}

// PreOrder использует явный стек. Правого кладём первым, чтобы левый вышел первым.
// Время O(n), результат O(n), дополнительный стек O(h+1).
func PreOrder(root *Node) []int {
	values := []int{}
	if root == nil {
		return values
	}
	stack := []*Node{root}
	for len(stack) > 0 {
		last := len(stack) - 1
		node := stack[last]
		// Снимаем top справа. Обнуляем старую ссылку, но весь массив остаётся выделен.
		stack[last] = nil
		stack = stack[:last]
		values = append(values, node.Value)
		// Из-за LIFO правую ветвь добавляем раньше левой, чтобы посетить Left первой.
		if node.Right != nil {
			stack = append(stack, node.Right)
		}
		if node.Left != nil {
			stack = append(stack, node.Left)
		}
	}
	return values
}

// LevelOrder использует FIFO с индексом head, без copy при каждом извлечении.
// Очищаем обработанную ссылку. Очередь хранит до O(n) слотов за весь обход,
// даже когда ширина живого фронта меньше. Результат также O(n), время O(n).
func LevelOrder(root *Node) []int {
	values := []int{}
	if root == nil {
		return values
	}
	queue := []*Node{root}
	for head := 0; head < len(queue); head++ {
		node := queue[head]
		// head двигается вперёд: queue=queue[1:] и copy каждого извлечения не нужны.
		// Ссылка очищается, но размер массива этой версии очереди за обход — O(n).
		queue[head] = nil
		values = append(values, node.Value)
		if node.Left != nil {
			queue = append(queue, node.Left)
		}
		if node.Right != nil {
			queue = append(queue, node.Right)
		}
	}
	return values
}
