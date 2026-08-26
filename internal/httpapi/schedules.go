package httpapi

import (
	"net/http"
	"yunbian-xunhang/internal/domain"
)

func (s *Server) listSchedules(w http.ResponseWriter, r *http.Request) {
	farmID, err := queryID(r, "farm_id", "farm")
	if err != nil {
		writeError(w, err)
		return
	}
	values, err := s.app.ListSchedules(r.Context(), farmID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"items": values})
}
func (s *Server) createSchedule(w http.ResponseWriter, r *http.Request) {
	var input domain.IrrigationSchedule
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, err)
		return
	}
	value, err := s.app.CreateSchedule(r.Context(), input, actor(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 201, value)
}
