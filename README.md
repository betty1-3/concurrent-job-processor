
# Concurrent Job Processing System

A concurrent job processing system built using Go (Golang).
It uses Goroutines, Channels, Mutex, WaitGroups and Context
to process multiple jobs simultaneously.

## Features

- Concurrent job processing using Goroutines
- Worker pool architecture
- Channel-based job distribution
- Job status tracking
- Automatic retry mechanism
- Thread-safe job management using Mutex
- Worker synchronization using WaitGroup
- Graceful shutdown using Context
- REST APIs for job submission and tracking

## Project Structure

```text
concurrent-job-processor/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── api/
│   │   └── handlers.go
│   ├── job/
│   │   ├── model.go
│   │   └── manager.go
│   └── worker/
│       └── pool.go
├── go.mod
├── README.md
└── .gitignore
```

## Requirements

- Go 1.22 or newer

## Installation

Clone the repository:

```bash
git clone YOUR_GITHUB_REPOSITORY_URL
cd concurrent-job-processor
```

Install dependencies:

```bash
go mod tidy
```

## Run the application

```bash
go run ./cmd/server
```

Server runs at:

http://localhost:8080

## API Endpoints

### 1. Submit a Job

POST /jobs

Example request:

```json
{
  "type": "email",
  "payload": "Send welcome email",
  "max_retries": 3
}
```

### 2. Get a Job

GET /jobs/{id}

### 3. Get All Jobs

GET /jobs

### 4. Health Check

GET /health

## Job Statuses

- Pending
- Processing
- Completed
- Failed

## Concurrency Concepts

| Concept | Implementation |
|---|---|
| Goroutines | Multiple workers |
| Channels | Job distribution |
| Mutex | Thread-safe job storage |
| WaitGroup | Worker synchronization |
| Context | Graceful shutdown |

## Testing

Run:

```bash
go test ./...
```

Run with race detection:

```bash
go run -race ./cmd/server
```

## Author

Your Name
