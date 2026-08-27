package httpapi

import (
	"net/http"
	"yunbian-xunhang/internal/domain"
)

func (s *Server) listTemplates(w http.ResponseWriter, r *http.Request) {
	farmID, err := queryID(r, "farm_id", "farm")
	if err != nil {
		writeError(w, err)
		return
	}
	values, err := s.app.ListTemplates(r.Context(), farmID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"items": values})
}
func (s *Server) createTemplate(w http.ResponseWriter, r *http.Request) {
	var input struct {
		FarmID      domain.ID                   `json:"farm_id"`
		Name        string                      `json:"name"`
		Description string                      `json:"description"`
		Parameters  domain.IrrigationParameters `json:"parameters"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, err)
		return
	}
	value, err := s.app.CreateTemplate(r.Context(), input.FarmID, input.Name, input.Description, actor(r), input.Parameters)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 201, value)
}
func (s *Server) submitTemplate(w http.ResponseWriter, r *http.Request) {
	templateID, err := pathID(r, "template", "tpl")
	if err != nil {
		writeError(w, err)
		return
	}
	versionID, err := pathID(r, "version", "ver")
	if err != nil {
		writeError(w, err)
		return
	}
	value, err := s.app.SubmitTemplateVersion(r.Context(), templateID, versionID, actor(r), revision(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, value)
}
func (s *Server) reviewTemplate(w http.ResponseWriter, r *http.Request) {
	templateID, err := pathID(r, "template", "tpl")
	if err != nil {
		writeError(w, err)
		return
	}
	versionID, err := pathID(r, "version", "ver")
	if err != nil {
		writeError(w, err)
		return
	}
	var input struct {
		Approve bool   `json:"approve"`
		Reason  string `json:"reason"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, err)
		return
	}
	value, err := s.app.ReviewTemplateVersion(r.Context(), templateID, versionID, input.Approve, actor(r), input.Reason, revision(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, value)
}
