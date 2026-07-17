package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mango-prep/mango-prep/internal/model"
)

// WriteHealthJSON writes the health check response.
func WriteHealthJSON(w http.ResponseWriter, pool *pgxpool.Pool, version string) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	status := "ok"
	if err := pool.Ping(ctx); err != nil {
		status = "degraded"
	}

	writeJSON(w, http.StatusOK, model.HealthResponse{
		Status:  status,
		Version: version,
	})
}
