package mq

import models "job-proc-models"

type Mq interface {
	PutJob(job models.Job) error
	ReadResult(chan<- models.Job)
}
