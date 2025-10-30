package db

import (
	"errors"
	models "job-proc-models"
	"sync"
)

// MemDBImpl is an in-memory implementation of db
// note that the mutex isnt a pointer, even though it is unsafe to pass it as value
// this is because this struct is supposed to be passed only as a pointer, and hence
// using mx as a pointer would add redundant indirection
type MemDBImpl struct {
	store map[int]models.Job
	mx    sync.RWMutex
	idSeq uint64
}

func NewMemDBImpl() *MemDBImpl {
	return &MemDBImpl{
		store: map[int]models.Job{},
		mx:    sync.RWMutex{},
		idSeq: 1,
	}
}

func (m *MemDBImpl) CreateJob(job *models.Job) (*models.Job, error) {
	m.mx.Lock()
	defer m.mx.Unlock()

	job.Id = int(m.idSeq)
	m.store[job.Id] = *job
	m.idSeq++

	return job, nil
}

func (m *MemDBImpl) ReadJob(id int) (*models.Job, error) {
	m.mx.RLock()
	defer m.mx.RUnlock()

	if id > int(m.idSeq) {
		return nil, errors.New("not found")
	}

	mod := m.store[id]

	return &models.Job{
		Id:       mod.Id,
		ProcTime: mod.ProcTime,
		Message:  mod.Message,
		Status:   mod.Status,
	}, nil
}

func (m *MemDBImpl) UpdateJob(job *models.Job) (*models.Job, error) {
	m.mx.Lock()
	defer m.mx.Unlock()

	if job.Id > int(m.idSeq) {
		return nil, errors.New("not found")
	}
	m.store[job.Id] = models.Job{
		Id:       job.Id,
		Message:  job.Message,
		Status:   job.Status,
		ProcTime: job.ProcTime,
	}

	return job, nil
}
