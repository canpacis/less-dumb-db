package db

type ListNode[T comparable] struct {
	Value T
	Next  *ListNode[T]
}

type LinkedList[T comparable] struct {
	head   *ListNode[T]
	length int
}

func (l *LinkedList[T]) PushFront(v T) {
	n := &ListNode[T]{Value: v, Next: l.head}
	l.head = n
	l.length++
}

func (l *LinkedList[T]) PushBack(v T) {
	n := &ListNode[T]{Value: v}
	if l.head == nil {
		l.head = n
		l.length++
		return
	}
	current := l.head
	for current.Next != nil {
		current = current.Next
	}
	current.Next = n
	l.length++
}

func (l *LinkedList[T]) Remove(v T) bool {
	if l.head == nil {
		return false
	}
	if l.head.Value == v {
		l.head = l.head.Next
		l.length--
		return true
	}
	previous := l.head
	for current := previous.Next; current != nil; current = current.Next {
		if current.Value == v {
			previous.Next = current.Next
			l.length--
			return true
		}
		previous = current
	}
	return false
}

func (l LinkedList[T]) Last() (T, bool) {
	if l.head == nil {
		var zero T
		return zero, false
	}
	current := l.head
	for current.Next != nil {
		current = current.Next
	}
	return current.Value, true
}

func NewLinkedList[T comparable]() *LinkedList[T] {
	return &LinkedList[T]{}
}
