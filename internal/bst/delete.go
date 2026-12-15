package bst

// Delete удаляет ключ и сообщает, был ли он в дереве. Отсутствие ничего не меняет.
// Это дополнительный полный разбор трёх случаев: лист, один ребёнок, два ребёнка.
// O(h+1) времени, O(1) дополнительной памяти: поиск и замена выполняются итеративно.
// Балансировка не добавляется. Root остаётся ссылкой для чтения; при двух детях
// существующий узел получает ключ преемника, поэтому адрес узла не является ID ключа.
func (t *Tree) Delete(value int) bool {
	// Как в Insert, храним адрес связи, а не только адрес самого узла.
	link := &t.root
	for *link != nil && (*link).Value != value {
		if value < (*link).Value {
			link = &(*link).Left
		} else {
			link = &(*link).Right
		}
	}
	if *link == nil {
		return false
	}

	removed := *link
	switch {
	case removed.Left == nil:
		// Нет левого: правый занимает место узла. Для листа Right тоже nil.
		*link = removed.Right
	case removed.Right == nil:
		// Есть только левый: подключаем его к прежнему родителю или t.root.
		*link = removed.Left
	default:
		// Преемник — минимум ПРАВОГО поддерева, то есть первый в inorder после value.
		// У него нет левого ребёнка, но правый может быть: его нельзя потерять.
		successorLink := &removed.Right
		for (*successorLink).Left != nil {
			successorLink = &(*successorLink).Left
		}
		successor := *successorLink
		removed.Value = successor.Value
		*successorLink = successor.Right
		removed = successor // Физически отсоединён именно преемник.
	}

	// Старая внешняя ссылка на удалённый узел больше не удерживает его поддеревья.
	removed.Left, removed.Right = nil, nil
	t.size-- // Ровно один узел, независимо от выбранного случая.
	return true
}
