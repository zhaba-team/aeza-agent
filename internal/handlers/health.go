package handlers

import (
	"encoding/json"
	"net/http"

	"sourcecraft.dev/zhaba-team/aeza-agent/internal/rabbit"
)

type HealthHandler struct {
	monitor *rabbit.Monitor
}

func NewHealthHandler(monitor *rabbit.Monitor) *HealthHandler {
	return &HealthHandler{monitor: monitor}
}

func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	health := h.monitor.HealthCheck()

	w.Header().Set("Content-Type", "application/json")

	if !health["rabbitmq_connected"].(bool) {
		w.WriteHeader(http.StatusServiceUnavailable)
	} else {
		w.WriteHeader(http.StatusOK)
	}

	json.NewEncoder(w).Encode(health)
}
