// internal/worker/pool.go
package worker

import (
	"sync"
)

type Pool struct {
	workers   int
	taskQueue chan func()
	wg        sync.WaitGroup
}

func NewPool(workers int) *Pool {
	p := &Pool{
		workers:   workers,
		taskQueue: make(chan func(), workers*2),
	}

	p.start()
	return p
}

func (p *Pool) start() {
	for i := 0; i < p.workers; i++ {
		go func() {
			for task := range p.taskQueue {
				task()
			}
		}()
	}
}

func (p *Pool) Submit(task func()) {
	p.taskQueue <- task
}

func (p *Pool) Close() {
	close(p.taskQueue)
}
