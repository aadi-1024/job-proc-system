package worker

import (
	"context"
	"sync"
)

type Worker[T any] struct {
	ctx        context.Context
	res        chan T
	jobs       chan T
	workerFunc func(T) T
	wg         *sync.WaitGroup
}

func NewWorker[T any](jobs, res chan T, ctx context.Context, workerFunc func(T) T, wg *sync.WaitGroup) *Worker[T] {
	s := &Worker[T]{
		jobs:       jobs,
		res:        res,
		ctx:        ctx,
		workerFunc: workerFunc,
		wg:         wg,
	}

	return s
}

func (s *Worker[T]) Start() {
Loop:
	for {
		select {
		case <-s.ctx.Done():
			break Loop
		case job := <-s.jobs:
			s.res <- s.workerFunc(job)
		}
	}
	s.wg.Done()
}
