package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/rs/zerolog/log"
)

// HealthHandler handles health check requests
type HealthHandler struct {
	db *sql.DB
}

// NewHealthHandler creates a new HealthHandler
func NewHealthHandler(db *sql.DB) *HealthHandler {
	return &HealthHandler{db: db}
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status    string            `json:"status"`
	Checks    map[string]string `json:"checks,omitempty"`
	Timestamp string            `json:"timestamp"`
}

// HealthCheck handles GET /health
func (h *HealthHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	logger := log.Ctx(r.Context())

	response := HealthResponse{
		Status:    "ok",
		Checks:    make(map[string]string),
		Timestamp: time.Now().Format(time.RFC3339),
	}

	// Check database connectivity
	ctx := r.Context()
	if err := h.db.PingContext(ctx); err != nil {
		logger.Error().Err(err).Msg("Database health check failed")
		response.Status = "degraded"
		response.Checks["database"] = "unhealthy: " + err.Error()

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(response)
		return
	}

	response.Checks["database"] = "healthy"

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// ReadinessCheck handles GET /ready - for Kubernetes readiness probe
func (h *HealthHandler) ReadinessCheck(w http.ResponseWriter, r *http.Request) {
	// Check if database is ready
	ctx := r.Context()
	if err := h.db.PingContext(ctx); err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ready"))
}

// LivenessCheck handles GET /live - for Kubernetes liveness probe
func (h *HealthHandler) LivenessCheck(w http.ResponseWriter, r *http.Request) {
	// Simple check that the service is running
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("alive"))
}
