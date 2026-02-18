package processor

import (
	"container/list"
	"sync"
)

type FileQueue struct {
	mu    sync.Mutex
	queue *list.List
}

func NewFileQueue() *FileQueue {
	return &FileQueue{
		queue: list.New(),
	}
}

func (q *FileQueue) Enqueue(file string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.queue.PushBack(file)
}

func (q *FileQueue) Dequeue() (string, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()

	if q.queue.Len() == 0 {
		return "", false
	}

	e := q.queue.Front()
	q.queue.Remove(e)
	return e.Value.(string), true
}

func (q *FileQueue) Size() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.queue.Len()
}
