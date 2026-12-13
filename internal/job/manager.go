package job

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type Manager struct {
	mu    sync.RWMutex
	jobs  map[string]Job
	queue chan Job
}

func NewManager(queueSize int) *Manager {
	return &Manager{
		jobs:  make(map[string]Job),
		queue: make(chan Job, queueSize),
	}
}

func (m *Manager) Submit(jobType, payload string, maxRetries int) (Job, error) {
	if jobType == "" || payload == "" {
		return Job{}, errors.New("job type and payload are required")
	}

	now := time.Now()

	newJob := Job{
		ID:         fmt.Sprintf("job-%d", now.UnixNano()),
		Type:       jobType,
		Payload:    payload,
		Status:     Pending,
		Attempts:   0,
		MaxRetries: maxRetries,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	m.mu.Lock()
	m.jobs[newJob.ID] = newJob
	m.mu.Unlock()

	select {
	case m.queue <- newJob:
		return newJob, nil
	default:
		m.mu.Lock()
		delete(m.jobs, newJob.ID)
		m.mu.Unlock()
		return Job{}, errors.New("job queue is full")
	}
}

func (m *Manager) Get(id string) (Job, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	j, exists := m.jobs[id]
	return j, exists
}

func (m *Manager) GetAll() []Job {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]Job, 0, len(m.jobs))

	for _, j := range m.jobs {
		result = append(result, j)
	}

	return result
}

func (m *Manager) Update(
	id string,
	status JobStatus,
	attempts int,
	jobErr string,
) {
	m.mu.Lock()
	defer m.mu.Unlock()

	j, exists := m.jobs[id]
	if !exists {
		return
	}

	j.Status = status
	j.Attempts = attempts
	j.Error = jobErr
	j.UpdatedAt = time.Now()

	m.jobs[id] = j
}

func (m *Manager) Jobs() <-chan Job {
	return m.queue
}

func (m *Manager) Close() {
	close(m.queue)
}
