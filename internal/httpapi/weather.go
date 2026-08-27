package httpapi

import (
	"net/http"
	"time"
	"yunbian-xunhang/internal/domain"
)

func (s *Server) listWeather(w http.ResponseWriter, r *http.Request) {
	farmID, err := queryID(r, "farm_id", "farm")
	if err != nil {
		writeError(w, err)
		return
	}
	values, err := s.app.ListWeather(r.Context(), farmID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"items": values})
}
func (s *Server) createWeather(w http.ResponseWriter, r *http.Request) {
	var input struct {
		FarmID     domain.ID          `json:"farm_id"`
		FieldIDs   []domain.ID        `json:"field_ids"`
		Kind       domain.WeatherKind `json:"kind"`
		Severity   domain.Severity    `json:"severity"`
		SourceKey  string             `json:"source_key"`
		StartsAt   time.Time          `json:"starts_at"`
		EndsAt     time.Time          `json:"ends_at"`
		ObservedAt time.Time          `json:"observed_at"`
		RainfallMM float64            `json:"rainfall_mm"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, err)
		return
	}
	event, err := domain.NewWeatherEvent(input.FarmID, input.FieldIDs, input.Kind, input.Severity, input.SourceKey, input.StartsAt, input.EndsAt, input.ObservedAt, time.Now().UTC())
	if err != nil {
		writeError(w, err)
		return
	}
	event.RainfallMM = input.RainfallMM
	value, paused, err := s.app.RecordWeather(r.Context(), event, actor(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 201, map[string]any{"event": value, "paused_rollouts": paused})
}
func (s *Server) resolveWeather(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id", "weather")
	if err != nil {
		writeError(w, err)
		return
	}
	value, err := s.app.ResolveWeather(r.Context(), id, actor(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, value)
}
