package httpapi

import (
	"net/http"
	"time"
	"yunbian-xunhang/internal/domain"
)

func (s *Server) listObservations(w http.ResponseWriter, r *http.Request) {
	farmID, err := queryID(r, "farm_id", "farm")
	if err != nil {
		writeError(w, err)
		return
	}
	values, err := s.app.ListObservations(r.Context(), farmID, pageLimit(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": values})
}

func (s *Server) createObservation(w http.ResponseWriter, r *http.Request) {
	var input struct {
		FarmID          domain.ID `json:"farm_id"`
		FieldID         domain.ID `json:"field_id"`
		DeviceID        domain.ID `json:"device_id"`
		Sequence        uint64    `json:"sequence"`
		ObservedAt      time.Time `json:"observed_at"`
		MoisturePercent float64   `json:"moisture_percent"`
		TemperatureC    float64   `json:"temperature_c"`
		BatteryPercent  float64   `json:"battery_percent"`
		RainfallMM      float64   `json:"rainfall_mm"`
		FlowLiters      float64   `json:"flow_liters"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, err)
		return
	}
	observation, err := domain.NewObservation(input.FarmID, input.FieldID, input.DeviceID, input.Sequence, input.ObservedAt, time.Now().UTC(), input.MoisturePercent, input.TemperatureC, input.BatteryPercent, input.RainfallMM, input.FlowLiters)
	if err != nil {
		writeError(w, err)
		return
	}
	result, err := s.app.IngestObservation(r.Context(), observation)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (s *Server) listAlerts(w http.ResponseWriter, r *http.Request) {
	farmID, err := queryID(r, "farm_id", "farm")
	if err != nil {
		writeError(w, err)
		return
	}
	values, err := s.app.ListAlerts(r.Context(), farmID, pageLimit(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": values})
}
