package main

import (
	db "job-proc-db"
	mq "job-proc-mq"
	"log"

	"github.com/labstack/echo/v4"
)

type Config struct {
	Queue mq.Mq
	Db    db.Db
}

func main() {
	cfg := &Config{}
	e := echo.New()

	postgres, err := db.NewPostgresImpl("postgres://postgres:password@localhost:5432/jobs")
	if err != nil {
		log.Fatalln(err.Error())
	}
	cfg.Db = postgres
	log.Println("connected to database")

	kafka, err := mq.NewKafkaMQImpl("jobs", "results")
	if err != nil {
		log.Fatalln(err.Error())
	}
	cfg.Queue = kafka
	defer kafka.Stop()
	log.Println("connected to mq")

	setupRoutes(e, cfg)

	if err := e.Start(":8080"); err != nil {
		log.Println(err.Error())
	}
}
