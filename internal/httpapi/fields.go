package httpapi

import (
	"net/http"
	"yunbian-xunhang/internal/domain"
)

func (s *Server) listFields(w http.ResponseWriter, r *http.Request) {
	farmID, err := queryID(r, "farm_id", "farm")
	if err != nil {
		writeError(w, err)
		return
	}
	values, err := s.app.ListFields(r.Context(), farmID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"items": values})
}
func (s *Server) createField(w http.ResponseWriter, r *http.Request) {
	var input struct {
		FarmID   domain.ID            `json:"farm_id"`
		Name     string               `json:"name"`
		Crop     string               `json:"crop"`
		Timezone string               `json:"timezone"`
		Soil     domain.SoilType      `json:"soil"`
		AreaMu   float64              `json:"area_mu"`
		Windows  []domain.LocalWindow `json:"windows"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, err)
		return
	}
	value, err := s.app.CreateField(r.Context(), input.FarmID, input.Name, input.Crop, input.Timezone, input.Soil, input.AreaMu, input.Windows, actor(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 201, value)
}
