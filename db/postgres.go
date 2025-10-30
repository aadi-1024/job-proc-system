package db

import (
	"job-proc-models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type PostgresImpl struct {
	db *gorm.DB
}

func NewPostgresImpl(dsn string) (*PostgresImpl, error) {
	db, err := gorm.Open(postgres.Open(dsn))
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(&models.Job{}); err != nil {
		return nil, err
	}

	return &PostgresImpl{db}, err
}

func (p *PostgresImpl) CreateJob(job *models.Job) (*models.Job, error) {
	job.Status = "created"
	res := p.db.Create(job)

	return job, res.Error
}

func (p *PostgresImpl) ReadJob(id int) (*models.Job, error) {
	job := &models.Job{Id: id}
	err := p.db.First(job).Error

	return job, err
}

func (p *PostgresImpl) UpdateJob(job *models.Job) (*models.Job, error) {
	err := p.db.UpdateColumns(job).Error

	return job, err
}
