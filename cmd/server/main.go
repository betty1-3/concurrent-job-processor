package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"concurrent-job-processor/internal/api"
	"concurrent-job-processor/internal/job"
	"concurrent-job-processor/internal/worker"
)

func main() {
	// Create the job manager.
	manager := job.NewManager(100)

	// Create a worker pool with 3 workers.
	pool := worker.NewPool(manager, 3)

	// Start the workers.
	pool.Start()

	// Setup REST APIs.
	handler := api.NewHandler(manager)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// Listen for shutdown signals.
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// Start HTTP server.
	serverErrors := make(chan error, 1)

	go func() {
		log.Println("Server running at http://localhost:8080")
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		log.Println("Shutdown signal received")

	case err := <-serverErrors:
		if err != nil && err != http.ErrServerClosed {
			log.Printf("Server error: %v", err)
		}
	}

	// Stop accepting requests and finish active HTTP handlers.
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP shutdown error: %v", err)
		server.Close()
	}

	// Close job queue so workers finish queued jobs and exit.
	manager.Close()

	// Wait for all workers.
	pool.Wait()

	log.Println("Application shut down successfully")
}
