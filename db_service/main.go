package main

import (
	"context"
	db "job-proc-db"
	models "job-proc-models"
	mq "job-proc-mq"
	"job-proc-workers/pool"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

func main() {
	kafka, err := mq.NewKafkaMQImpl("results", "results")
	if err != nil {
		log.Fatalln(err.Error())
	}
	log.Println("db_service: connected to MQ")

	res := make(chan models.Job, 32)
	go kafka.ReadResult(res)

	pg, err := db.NewPostgresImpl("postgres://postgres:password@localhost:5432/jobs")
	if err != nil {
		log.Fatalln(err.Error())
	}
	log.Println("db_service: connected to DB")

	workerFunc := func(job models.Job) models.Job {
		ret, err := pg.UpdateJob(&job)
		if err != nil {
			log.Println(err.Error())
		}
		return *ret
	}

	wPool := pool.NewPool(32, workerFunc)
	go wPool.Start()

	log.Println("db_service: started worker pool")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	ctx, cancel := context.WithCancel(context.Background())

	wg := sync.WaitGroup{}
	wg.Add(1)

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

	<-quit
	log.Println("db_service: received quit signal")
	cancel()
	wPool.Stop()
	kafka.Stop()
	wg.Wait()
}
