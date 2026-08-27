package httpapi

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed static/*
var staticFiles embed.FS

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.health)
	s.mux.HandleFunc("GET /readyz", s.ready)
	s.mux.HandleFunc("GET /api/v1/farms", s.listFarms)
	s.mux.HandleFunc("POST /api/v1/farms", s.createFarm)
	s.mux.HandleFunc("GET /api/v1/fields", s.listFields)
	s.mux.HandleFunc("POST /api/v1/fields", s.createField)
	s.mux.HandleFunc("GET /api/v1/devices", s.listDevices)
	s.mux.HandleFunc("POST /api/v1/devices", s.createDevice)
	s.mux.HandleFunc("POST /api/v1/devices/{id}/heartbeat", s.heartbeat)
	s.mux.HandleFunc("GET /api/v1/templates", s.listTemplates)
	s.mux.HandleFunc("POST /api/v1/templates", s.createTemplate)
	s.mux.HandleFunc("POST /api/v1/templates/{template}/versions/{version}/submit", s.submitTemplate)
	s.mux.HandleFunc("POST /api/v1/templates/{template}/versions/{version}/review", s.reviewTemplate)
	s.mux.HandleFunc("GET /api/v1/rollouts", s.listRollouts)
	s.mux.HandleFunc("POST /api/v1/rollouts", s.createRollout)
	s.mux.HandleFunc("GET /api/v1/rollouts/{id}", s.getRollout)
	s.mux.HandleFunc("POST /api/v1/rollouts/{id}/{action}", s.rolloutAction)
	s.mux.HandleFunc("GET /api/v1/weather-events", s.listWeather)
	s.mux.HandleFunc("POST /api/v1/weather-events", s.createWeather)
	s.mux.HandleFunc("POST /api/v1/weather-events/{id}/resolve", s.resolveWeather)
	s.mux.HandleFunc("GET /api/v1/drifts", s.listDrifts)
	s.mux.HandleFunc("POST /api/v1/drifts/{id}/{action}", s.driftAction)
	s.mux.HandleFunc("GET /api/v1/schedules", s.listSchedules)
	s.mux.HandleFunc("POST /api/v1/schedules", s.createSchedule)
	s.mux.HandleFunc("GET /api/v1/dashboard", s.dashboard)
	s.mux.HandleFunc("GET /api/v1/audit-events", s.audit)
	s.mux.HandleFunc("GET /api/v1/observations", s.listObservations)
	s.mux.HandleFunc("POST /api/v1/observations", s.createObservation)
	s.mux.HandleFunc("GET /api/v1/alerts", s.listAlerts)
	assets, _ := fs.Sub(staticFiles, "static")
	s.mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServer(http.FS(assets))))
	s.mux.HandleFunc("GET /", s.index)
}

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	payload, err := staticFiles.ReadFile("static/index.html")
	if err != nil {
		http.Error(w, "前端资源不可用", 500)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(payload)
}
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]string{"status": "ok", "service": "云边巡航"})
}
func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	if err := s.app.Ready(r.Context()); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ready"})
}
