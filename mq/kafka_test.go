package mq_test

import (
	models "job-proc-models"
	mq "job-proc-mq"
	"testing"
)

func TestPutJob(t *testing.T) {
	mq, err := mq.NewKafkaMQImpl("jobs", "jobs")
	defer mq.Stop()

	if err != nil {
		t.Fatal(err.Error())
	}

	job := models.Job{
		Id:       1,
		Message:  "hi",
		ProcTime: 3,
	}
	if err := mq.PutJob(job); err != nil {
		t.Fatal(err.Error())
	}
}

func TestReadJob(t *testing.T) {
	mq, err := mq.NewKafkaMQImpl("jobs", "jobs")
	defer mq.Stop()

	if err != nil {
		t.Fatal(err.Error())
	}

	res := make(chan models.Job, 1)

	go mq.ReadResult(res)

	job := <-res

	if job.Id != 1 || job.Message != "hi" || job.ProcTime != 3 {
		t.Fatalf("%v", job)
	}
}
