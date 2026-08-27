package httpapi

import "net/http"

func (s *Server) listFarms(w http.ResponseWriter, r *http.Request) {
	values, err := s.app.ListFarms(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"items": values})
}
func (s *Server) createFarm(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name     string `json:"name"`
		Region   string `json:"region"`
		Timezone string `json:"timezone"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, err)
		return
	}
	value, err := s.app.CreateFarm(r.Context(), input.Name, input.Region, input.Timezone, actor(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 201, value)
}
