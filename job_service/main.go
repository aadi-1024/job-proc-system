package main

import (
	"context"
	models "job-proc-models"
	mq "job-proc-mq"
	"job-proc-workers/pool"
	"log"
	"math/rand"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func workerFunc(job models.Job) models.Job {
	time.Sleep(time.Duration(job.ProcTime) * time.Second)
	if rand.Intn(10) == 0 {
		job.Status = "failed"
	} else {
		job.Status = "processed"
	}
	return job
}

func main() {
	kafka, err := mq.NewKafkaMQImpl("results", "jobs")
	if err != nil {
		log.Fatalln(err.Error())
	}
	log.Println("job_service: connected to MQ")

	res := make(chan models.Job, 32)
	go kafka.ReadResult(res)

	wPool := pool.NewPool(32, workerFunc)
	go wPool.Start()

	log.Println("job_service: started worker pool")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	ctx, cancel := context.WithCancel(context.Background())

	wg := sync.WaitGroup{}
	wg.Add(2)

	//function to write jobs to pool
	go func() {
		defer wg.Done()
	Loop:
		for {
			select {
			case job := <-res:
				wPool.Jobs <- job
			case <-ctx.Done():
				break Loop
			}
		}
	}()

	//function to read jobs from pool
	go func() {
		defer wg.Done()
	Loop:
		for {
			select {
			case job := <-wPool.Res:
				if err := kafka.PutJob(job); err != nil {
					log.Printf("couldnt put job: %v\n", err.Error())
				}
			case <-ctx.Done():
				break Loop
			}
		}
	}()

	<-quit
	log.Println("job_service: received quit signal")
	cancel()
	wPool.Stop()
	kafka.Stop()
	wg.Wait()
}
