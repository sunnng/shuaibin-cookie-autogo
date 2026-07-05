package ui

import (
	"encoding/json"
	"fmt"
	"net/http"

	"app/internal/engine"
)

// WebServer Web 管理面板服务
type WebServer struct {
	engine *engine.Engine
	port   int
	server *http.Server
}

// NewWebServer 创建 Web 服务
func NewWebServer(eng *engine.Engine, port int) *WebServer {
	mux := http.NewServeMux()
	s := &WebServer{
		engine: eng,
		port:   port,
		server: &http.Server{Addr: fmt.Sprintf(":%d", port), Handler: mux},
	}

	mux.HandleFunc("/api/status", s.handleStatus)
	mux.HandleFunc("/api/tasks/", s.handleTasks)

	return s
}

func (s *WebServer) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	status := s.engine.Status()
	writeJSON(w, status)
}

func (s *WebServer) handleTasks(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Path[len("/api/tasks/"):]
	if name == "" {
		http.Error(w, "task name required", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodPost:
		if err := s.engine.RunTask(name); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]string{"status": "triggered", "task": name})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

// Start 启动 Web 服务（非阻塞）
func (s *WebServer) Start() error {
	go func() {
		_ = s.server.ListenAndServe()
	}()
	return nil
}

// Stop 停止 Web 服务
func (s *WebServer) Stop() error {
	return s.server.Close()
}
