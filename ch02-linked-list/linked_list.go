package linkedlist

type node struct {
	value int
	next  *node
}

type List struct {
	head *node
	size int
}

func New() *List {
	return &List{}
}

func (l *List) PushFront(v int) {
	newNode := &node{
		value: v,
		next:  l.head,
	}
	l.head = newNode
	l.size++
}

func (l *List) PushBack(v int) {
	// empty list
	if l.head == nil {
		l.head = &node{
			value: v,
		}
		l.size++
		return
	}

	// non-empty list
	current := l.head
	for current.next != nil {
		current = current.next
	}
	current.next = &node{
		value: v,
	}
	l.size++
}

func (l *List) Len() int {
	return l.size
}

func (l *List) ToSlice() []int {
	result := make([]int, 0, l.size)
	current := l.head
	for current != nil {
		result = append(result, current.value)
		current = current.next
	}
	return result
}
