package health

type HealthStatus struct {
	Status    string `json:"status"`
	App       string `json:"app"`
	Version   string `json:"version"`
	Env       string `json:"env"`
	Timestamp string `json:"timestamp"`
}
