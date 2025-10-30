package pool_test

import (
	models "job-proc-models"
	"job-proc-workers/pool"
	"math/rand"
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

func TestPool(t *testing.T) {
	f := func(job models.Job) models.Job {
		time.Sleep(time.Duration(job.ProcTime) * time.Second)
		if rand.Intn(10) == 0 {
			job.Status = "failed"
		} else {
			job.Status = "processed"
		}
		return job

	}
	pool := pool.NewPool(3, f)
	pool.Start()

	for _, v := range sampleJobs {
		pool.Jobs <- v
	}

	for range 3 {
		v := <-pool.Res
		t.Logf("%v - %v: %v\n", v.Id, v.Message, v.Status)
	}

	pool.Stop()
}
