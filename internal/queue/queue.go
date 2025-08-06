package queue

import "sync"

// Простая очередь на мапе и двусвязном списке
type Queue[T comparable] interface {
	// Загнать новый элемент в конец очереди, при ok=true получить выкинутый элемент из начала
	Enqueue(val T) (T, bool)
	// Переместить точно существующий элемент в конец очереди
	MoveToEnd(val T) bool
}

type node[T comparable] struct {
	val  T
	prev *node[T]
	next *node[T]
}

type lruQueue[T comparable] struct {
	cap   int
	nodes map[T]*node[T]
	head  *node[T]
	tail  *node[T]
	mu    sync.Mutex
}

func NewQueue[T comparable](cap int) *lruQueue[T] {
	return &lruQueue[T]{
		cap:   cap,
		nodes: make(map[T]*node[T]),
	}
}

func (q *lruQueue[T]) Enqueue(val T) (T, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()

	if n, ok := q.nodes[val]; ok {
		q.moveToTail(n)
		return *new(T), false
	}

	n := &node[T]{val: val}
	q.nodes[val] = n
	q.appendToTail(n)

	if len(q.nodes) > q.cap {
		old := q.head
		q.remove(old)
		delete(q.nodes, old.val)
		return old.val, true
	}

	return *new(T), false
}

func (q *lruQueue[T]) MoveToEnd(val T) bool {
	q.mu.Lock()
	defer q.mu.Unlock()

	n, ok := q.nodes[val]
	if !ok {
		return false
	}
	q.moveToTail(n)
	return true
}

// --- Внутренние методы

func (q *lruQueue[T]) appendToTail(n *node[T]) {
	if q.tail != nil {
		q.tail.next = n
		n.prev = q.tail
	} else {
		q.head = n
	}
	q.tail = n
}

func (q *lruQueue[T]) moveToTail(n *node[T]) {
	if n == q.tail {
		return
	}
	q.remove(n)
	q.appendToTail(n)
}

func (q *lruQueue[T]) remove(n *node[T]) {
	if n.prev != nil {
		n.prev.next = n.next
	} else {
		q.head = n.next
	}
	if n.next != nil {
		n.next.prev = n.prev
	} else {
		q.tail = n.prev
	}
	n.prev, n.next = nil, nil
}
