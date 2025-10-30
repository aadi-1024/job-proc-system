package db

import models "job-proc-models"

type Db interface {
	CreateJob(*models.Job) (*models.Job, error)
	ReadJob(int) (*models.Job, error)
	UpdateJob(*models.Job) (*models.Job, error)
}
