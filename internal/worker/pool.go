package worker

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"concurrent-job-processor/internal/job"
)

type Pool struct {
	manager   *job.Manager
	workers   int
	waitGroup sync.WaitGroup
}

func NewPool(manager *job.Manager, workers int) *Pool {
	return &Pool{
		manager: manager,
		workers: workers,
	}
}

func (p *Pool) Start() {
	for i := 1; i <= p.workers; i++ {
		p.waitGroup.Add(1)
		go p.worker(i)
	}
}

func (p *Pool) worker(id int) {
	defer p.waitGroup.Done()

	fmt.Printf("Worker %d started\n", id)

	for j := range p.manager.Jobs() {
		fmt.Printf("Worker %d picked up job %s\n", id, j.ID)
		p.processJob(j, id)
	}

	fmt.Printf("Worker %d stopped\n", id)
}

func (p *Pool) processJob(j job.Job, workerID int) {
	totalAttempts := j.MaxRetries + 1

	for attempt := 1; attempt <= totalAttempts; attempt++ {

		p.manager.Update(
			j.ID,
			job.Processing,
			attempt,
			"",
		)

		fmt.Printf(
			"Worker %d processing %s (attempt %d)\n",
			workerID,
			j.ID,
			attempt,
		)

		err := executeJob(j)

		if err == nil {
			p.manager.Update(
				j.ID,
				job.Completed,
				attempt,
				"",
			)

			fmt.Printf("Job %s completed\n", j.ID)
			return
		}

		fmt.Printf("Job %s failed: %v\n", j.ID, err)

		if attempt == totalAttempts {
			p.manager.Update(
				j.ID,
				job.Failed,
				attempt,
				err.Error(),
			)
			return
		}

		time.Sleep(time.Duration(attempt) * time.Second)
	}
}

func executeJob(j job.Job) error {
	time.Sleep(2 * time.Second)

	if strings.Contains(strings.ToLower(j.Payload), "fail") {
		return fmt.Errorf("simulated job execution failure")
	}

	return nil
}

func (p *Pool) Wait() {
	p.waitGroup.Wait()
}
