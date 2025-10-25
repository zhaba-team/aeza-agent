package server

import (
	"fmt"
	"net/http"
	"os"
	"strconv"

	"sourcecraft.dev/zhaba-team/aeza-agent/internal/component/output"
	"sourcecraft.dev/zhaba-team/aeza-agent/internal/handlers"
	"sourcecraft.dev/zhaba-team/aeza-agent/internal/rabbit"
)

type Server struct {
	monitor *rabbit.Monitor
	port    int
}

func NewServer(monitor *rabbit.Monitor) *Server {
	port := 8080
	if envPort := os.Getenv("HTTP_PORT"); envPort != "" {
		if p, err := strconv.Atoi(envPort); err == nil {
			port = p
		}
	}

	return &Server{
		monitor: monitor,
		port:    port,
	}
}

func (s *Server) Start() error {
	mux := http.NewServeMux()

	rootHandler := handlers.NewRootHandler()

	healthHandler := handlers.NewHealthHandler(s.monitor)
	readyHandler := handlers.NewReadyHandler(s.monitor)

	mux.HandleFunc("/", rootHandler.Root)
	mux.HandleFunc("/health", healthHandler.Health)
	mux.HandleFunc("/ready", readyHandler.Ready)

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", s.port),
		Handler: mux,
	}

	output.Green("[*] HTTP server starting on port: " + strconv.Itoa(s.port))

	return server.ListenAndServe()
}
