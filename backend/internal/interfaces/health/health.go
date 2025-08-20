package health

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// HealthChecker is a struct that holds health check functions
type HealthChecker struct {
	checks map[string]HealthCheckFunc
}

// HealthCheckFunc defines a function type for health checks
type HealthCheckFunc func(ctx context.Context) error

// NewHealthChecker creates a new HealthChecker with the provided health check functions
func NewHealthChecker(checks map[string]HealthCheckFunc) *HealthChecker {
	return &HealthChecker{
		checks: checks,
	}
}

func (hc *HealthChecker) Check(ctx context.Context) map[string]interface{} {
	return doHealthCheck(ctx, hc.checks)
}

// doHealthCheck performs a health check on the provided health check functions and returns the status of each check
func doHealthCheck(ctx context.Context, checks map[string]HealthCheckFunc) map[string]interface{} {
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

// DBHealthCheck is a health check function for the database
func DBHealthCheck(db *pgxpool.Pool) HealthCheckFunc {
	return func(ctx context.Context) error {
		return db.Ping(ctx)
	}
}
