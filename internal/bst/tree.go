// Package bst показывает несбалансированное двоичное дерево поиска.
// Значения уникальны: слева строго меньше, справа строго больше.
package bst

type Node struct {
	Value       int
	Left, Right *Node
}
type Tree struct {
	root *Node
	size int
}

func (t *Tree) Len() int { return t.size }

// Root нужен для изучения обходов. Возвращённые связи нельзя менять во время
// операций Tree. Поддерживается настоящее дерево без циклов и общих потомков.
func (t *Tree) Root() *Node { return t.root }

// Insert игнорирует повтор. Поиск O(h+1), один новый узел O(1) памяти.
// У отсортированного входа высота h=n-1, серия вставок может стоить O(n²).
func (t *Tree) Insert(value int) bool {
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
	*link = &Node{Value: value}
	t.size++
	return true
}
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
		stack[last] = nil
		stack = stack[:last]
		values = append(values, node.Value)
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
