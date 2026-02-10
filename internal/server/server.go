package server

import (
	"encoding/json"
	"net/http"
	"time"
)

type Server struct {
	mux *http.ServeMux
}

type DummyResponse struct {
	Message string      `json:"message"`
	Status  string      `json:"status"`
	Data    interface{} `json:"data,omitempty"`
}

func New() *Server {
	mux := http.NewServeMux()
	s := &Server{mux: mux}
	s.setupRoutes()
	return s
}

func (s *Server) setupRoutes() {
	s.mux.HandleFunc("/", s.handleRoot)
	s.mux.HandleFunc("/api/users", s.handleUsers)
	s.mux.HandleFunc("/api/status", s.handleStatus)
	s.mux.HandleFunc("/api/slow", s.handleSlow)
}

func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	resp := DummyResponse{
		Message: "Welcome to Dummy API Server",
		Status:  "ok",
	}
	json.NewEncoder(w).Encode(resp)
}

func (s *Server) handleUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	resp := DummyResponse{
		Message: "User list retrieved",
		Status:  "ok",
		Data: []map[string]interface{}{
			{"id": 1, "name": "Alice", "email": "alice@example.com"},
			{"id": 2, "name": "Bob", "email": "bob@example.com"},
			{"id": 3, "name": "Charlie", "email": "charlie@example.com"},
		},
	}
	json.NewEncoder(w).Encode(resp)
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	resp := DummyResponse{
		Message: "Server is running",
		Status:  "healthy",
		Data: map[string]interface{}{
			"uptime":  "100%",
			"version": "1.0.0",
		},
	}
	json.NewEncoder(w).Encode(resp)
}

func (s *Server) handleSlow(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	time.Sleep(2 * time.Second)
	resp := DummyResponse{
		Message: "Slow response completed",
		Status:  "ok",
		Data: map[string]interface{}{
			"delay_ms": 2000,
		},
	}
	json.NewEncoder(w).Encode(resp)
}

func (s *Server) Start(addr string) error {
	return http.ListenAndServe(addr, s.mux)
}
