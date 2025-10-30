package pool

import (
	"context"
	"job-proc-workers/worker"
	"sync"
)

type Pool[T any] struct {
	numWorkers int
	workers    []*worker.Worker[T]
	workerFunc func(T) T
	Jobs       chan T
	Res        chan T
	cancel     context.CancelFunc
	wg         *sync.WaitGroup
}

func NewPool[T any](numWorkers int, workerFunc func(T) T) *Pool[T] {
	p := &Pool[T]{numWorkers: numWorkers, workerFunc: workerFunc}

	p.workers = make([]*worker.Worker[T], numWorkers)
	jobs := make(chan T, max(32, numWorkers*2))
	res := make(chan T, max(32, numWorkers*2))
	ctx, cancel := context.WithCancel(context.Background())
	wg := &sync.WaitGroup{}

	p.Jobs = jobs
	p.Res = res
	p.cancel = cancel
	p.wg = wg

	for i := range numWorkers {
		p.workers[i] = worker.NewWorker(jobs, res, ctx, workerFunc, wg)
	}
	return p
}

func (p *Pool[T]) Start() {
	for _, v := range p.workers {
		p.wg.Add(1)
		go v.Start()
	}
}

func (p *Pool[T]) Stop() {
	p.cancel()
	p.wg.Wait()
}
