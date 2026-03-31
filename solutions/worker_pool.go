package solutions

import (
	"context"
	"sync"
)

// WorkerPool processes jobs concurrently with graceful shutdown.
type WorkerPool struct {
	jobs    chan func() error
	errors  chan error
	wg      sync.WaitGroup
	workers int
}

func NewWorkerPool(workers, queueSize int) *WorkerPool {
	return &WorkerPool{
		jobs:    make(chan func() error, queueSize),
		errors:  make(chan error, queueSize),
		workers: workers,
	}
}

func (p *WorkerPool) Start(ctx context.Context) {
	for i := 0; i < p.workers; i++ {
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case job, ok := <-p.jobs:
					if !ok {
						return
					}
					if err := job(); err != nil {
						p.errors <- err
					}
				}
			}
		}()
	}
}

func (p *WorkerPool) Submit(job func() error) { p.jobs <- job }
func (p *WorkerPool) Errors() <-chan error     { return p.errors }
func (p *WorkerPool) Shutdown()                { close(p.jobs); p.wg.Wait(); close(p.errors) }
