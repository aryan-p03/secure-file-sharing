package models

// HealthStatus represents the health status of the application
type HealthStatus struct {
	Status  string            `json:"status"`
	Details map[string]string `json:"details"`
}
