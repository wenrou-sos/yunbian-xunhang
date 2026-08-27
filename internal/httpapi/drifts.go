package httpapi

import (
	"net/http"
	"time"
)

func (s *Server) listDrifts(w http.ResponseWriter, r *http.Request) {
	farmID, err := queryID(r, "farm_id", "farm")
	if err != nil {
		writeError(w, err)
		return
	}
	values, err := s.app.ListDrifts(r.Context(), farmID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"items": values})
}
func (s *Server) driftAction(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id", "drift")
	if err != nil {
		writeError(w, err)
		return
	}
	action := r.PathValue("action")
	var input struct {
		Reason string    `json:"reason"`
		Until  time.Time `json:"until"`
	}
	if action != "repair" {
		if err := decodeJSON(w, r, &input); err != nil {
			writeError(w, err)
			return
		}
	}
	switch action {
	case "acknowledge":
		value, err := s.app.AcknowledgeDrift(r.Context(), id, actor(r), input.Reason)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, 200, value)
	case "accept":
		value, err := s.app.AcceptDrift(r.Context(), id, actor(r), input.Reason, input.Until)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, 200, value)
	case "repair":
		value, command, err := s.app.RepairDrift(r.Context(), id, actor(r))
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, 200, map[string]any{"drift": value, "command": command})
	default:
		writeJSON(w, 404, errorEnvelope{Error: errorBody{Code: "not_found", Message: "漂移操作不存在"}})
	}
}
