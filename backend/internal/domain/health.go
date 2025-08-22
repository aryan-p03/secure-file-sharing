package domain

type HealthStatus struct {
	Status  string            `json:"status"`
	Details map[string]string `json:"details"`
}
