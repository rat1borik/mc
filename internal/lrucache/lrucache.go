package lrucache

import (
	"fmt"
	"mc/internal/queue"
	"sync"
	"time"
)

type LRUCache[T comparable] interface {
	Get(k string) (T, error)
}

type lruCacheEl[T comparable] struct {
	value T
	ready chan struct{}
}

type lruCache[T comparable] struct {
	getter (func(string) T)
	mu     sync.RWMutex
	cache  map[string]*lruCacheEl[T]
	q      queue.Queue[string]
}

func NewLRUCache[T comparable](cap int, getter func(string) T) LRUCache[T] {
	return &lruCache[T]{
		cache:  make(map[string]*lruCacheEl[T]),
		q:      queue.NewQueue[string](cap),
		getter: getter,
	}
}

func (lc *lruCache[T]) Get(k string) (T, error) {
	start := time.Now()
	defer func() {
		fmt.Printf("elapsed %s\n", time.Since(start))
	}()

	lc.mu.RLock()

	// Проверяем, есть ли элемент либо кто-то начал грузить
	if val, ok := lc.cache[k]; ok {
		lc.mu.RUnlock()

		lc.q.MoveToEnd(k)

		// Паркуемся в ожидании
		<-val.ready
		return val.value, nil
	}

	lc.mu.RUnlock()
	lc.mu.Lock()

	// Повторная проверка — может кто-то уже вставил
	if val, ok := lc.cache[k]; ok {
		lc.mu.Unlock()

		lc.q.MoveToEnd(k)

		// Паркуемся в ожидании
		<-val.ready
		return val.value, nil
	}

	el := &lruCacheEl[T]{
		ready: make(chan struct{}),
	}

	lc.cache[k] = el

	// Сдвигаем очередь, смотрим что неактуально
	popped, ok := lc.q.Enqueue(k)
	if ok {
		// Удаляем неактуальное
		delete(lc.cache, popped)
	}

	lc.mu.Unlock()

	// Cпокойно грузим, все горутины с данным ключом теперь ждут именно нас
	got := lc.getter(k)
	el.value = got

	// Оповещаем о том, что все готово
	close(el.ready)

	return got, nil
}
