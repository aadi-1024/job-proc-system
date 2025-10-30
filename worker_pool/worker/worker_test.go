package worker_test

import (
	"context"
	models "job-proc-models"
	"job-proc-workers/worker"
	"math/rand"
	"sync"
	"testing"
	"time"
)

var sampleJobs = []models.Job{
	{
		Id:       1,
		Message:  "job 1",
		ProcTime: 3,
	},
	{
		Id:       2,
		Message:  "job 2",
		ProcTime: 5,
	},
	{
		Id:       3,
		Message:  "job 3",
		ProcTime: 1,
	},
}

func TestStubWorks(t *testing.T) {
	wg := &sync.WaitGroup{}
	wg.Add(1)
	jobs := make(chan models.Job, 3)
	res := make(chan models.Job, 3)

	ctx, cancel := context.WithCancel(context.Background())

	stubFunc := func(job models.Job) models.Job {
		time.Sleep(time.Duration(job.ProcTime) * time.Second)
		if rand.Intn(10) == 0 {
			job.Status = "failed"
		} else {
			job.Status = "processed"
		}
		return job
	}

	w := worker.NewWorker(jobs, res, ctx, stubFunc, wg)

	go w.Start()

	for _, v := range sampleJobs {
		jobs <- v
	}
	for range 3 {
		x := <-res
		t.Logf("%v - %v: %v\n", x.Id, x.Message, x.Status)
	}
	cancel()

	wg.Wait()
}
