package api

import (
	"encoding/json"
	"net/http"

	"concurrent-job-processor/internal/job"
)

type Handler struct {
	manager *job.Manager
}

func NewHandler(manager *job.Manager) *Handler {
	return &Handler{manager: manager}
}

// POST /jobs
func (h *Handler) SubmitJob(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Type       string `json:"type"`
		Payload    string `json:"payload"`
		MaxRetries int    `json:"max_retries"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if request.MaxRetries < 0 || request.MaxRetries > 10 {
		http.Error(w, "max_retries must be between 0 and 10", http.StatusBadRequest)
		return
	}

	newJob, err := h.manager.Submit(
		request.Type,
		request.Payload,
		request.MaxRetries,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(newJob)
}

// GET /jobs/{id}
func (h *Handler) GetJob(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	j, exists := h.manager.Get(id)

	if !exists {
		http.Error(w, "Job not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(j)
}

// GET /jobs
func (h *Handler) GetAllJobs(w http.ResponseWriter, r *http.Request) {
	jobs := h.manager.GetAll()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(jobs)
}

// Register all API routes.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /jobs", h.SubmitJob)
	mux.HandleFunc("GET /jobs/{id}", h.GetJob)
	mux.HandleFunc("GET /jobs", h.GetAllJobs)

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Server is running"))
	})

}
