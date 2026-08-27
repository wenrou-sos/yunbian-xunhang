package httpapi

import (
	"net/http"
	"time"
	"yunbian-xunhang/internal/domain"
)

func (s *Server) listDevices(w http.ResponseWriter, r *http.Request) {
	farmID, err := queryID(r, "farm_id", "farm")
	if err != nil {
		writeError(w, err)
		return
	}
	values, err := s.app.ListDevices(r.Context(), farmID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"items": values})
}
func (s *Server) createDevice(w http.ResponseWriter, r *http.Request) {
	var input struct {
		FarmID       domain.ID           `json:"farm_id"`
		FieldID      domain.ID           `json:"field_id"`
		Serial       string              `json:"serial"`
		Name         string              `json:"name"`
		Kind         domain.DeviceKind   `json:"kind"`
		Capabilities domain.Capabilities `json:"capabilities"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, err)
		return
	}
	value, err := s.app.CreateDevice(r.Context(), input.FarmID, input.FieldID, input.Serial, input.Name, input.Kind, input.Capabilities, actor(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 201, value)
}
func (s *Server) heartbeat(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id", "dev")
	if err != nil {
		writeError(w, err)
		return
	}
	var input struct {
		Sequence   uint64    `json:"sequence"`
		ReportedAt time.Time `json:"reported_at"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, err)
		return
	}
	value, compensation, err := s.app.DeviceHeartbeat(r.Context(), id, input.Sequence, input.ReportedAt)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"device": value, "compensation_created": compensation})
}
