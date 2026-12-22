package health

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

const checkTimeout = 3 * time.Second

// Checker reports whether a dependency is reachable.
type Checker func(context.Context) error

type response struct {
	Status   string `json:"status"`
	App      string `json:"app"`
	Postgres string `json:"postgres"`
	Redis    string `json:"redis"`
}

// Handler reports app, postgres and redis status without exposing error details.
func Handler(app string, postgres, redis Checker) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), checkTimeout)
		defer cancel()

		pgStatus := dependencyStatus(ctx, postgres)
		redisStatus := dependencyStatus(ctx, redis)
		overall := "ok"
		if pgStatus != "ok" || redisStatus != "ok" {
			overall = "unavailable"
		}
		code := http.StatusOK
		if overall != "ok" {
			code = http.StatusServiceUnavailable
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(response{
			Status:   overall,
			App:      app,
			Postgres: pgStatus,
			Redis:    redisStatus,
		})
	}
}

func dependencyStatus(ctx context.Context, check Checker) string {
	if check == nil {
		return "unknown"
	}
	if err := check(ctx); err != nil {
		return "unavailable"
	}
	return "ok"
}
