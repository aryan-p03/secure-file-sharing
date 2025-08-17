package health

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// HealthCheckFunc defines a function type for health checks
type HealthCheckFunc func(ctx context.Context) error

// DBHealthCheck is a health check function for the database
func DBHealthCheck(db *pgxpool.Pool) HealthCheckFunc {
	return func(ctx context.Context) error {
		return db.Ping(ctx)
	}
}

// DoHealthCheck performs a health check on the provided health check functions and returns the status of each check
func DoHealthCheck(ctx context.Context, checks map[string]HealthCheckFunc) map[string]interface{} {
	status := "healthy"
	services := make(map[string]string)
	for name, check := range checks {
		if err := check(ctx); err != nil {
			status = "unhealthy"
			services[name] = err.Error()
		} else {
			services[name] = "healthy"
		}
	}
	return map[string]interface{}{
		"status":  status,
		"details": services,
	}
}
