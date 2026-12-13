package job

import "time"

type JobStatus string

const (
	Pending    JobStatus = "Pending"
	Processing JobStatus = "Processing"
	Completed  JobStatus = "Completed"
	Failed     JobStatus = "Failed"
)

type Job struct {
	ID         string    `json:"id"`
	Type       string    `json:"type"`
	Payload    string    `json:"payload"`
	Status     JobStatus `json:"status"`
	Attempts   int       `json:"attempts"`
	MaxRetries int       `json:"max_retries"`
	Error      string    `json:"error,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
