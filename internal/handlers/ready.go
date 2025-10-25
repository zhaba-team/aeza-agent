package handlers

import (
	"net/http"

	"sourcecraft.dev/zhaba-team/aeza-agent/internal/rabbit"
)

type ReadyHandler struct {
	monitor *rabbit.Monitor
}

func NewReadyHandler(monitor *rabbit.Monitor) *ReadyHandler {
	return &ReadyHandler{monitor: monitor}
}

func (h *ReadyHandler) Ready(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if h.monitor.IsReady() {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "ready"}`))
	} else {
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte(`{"status": "not ready"}`))
	}
}
