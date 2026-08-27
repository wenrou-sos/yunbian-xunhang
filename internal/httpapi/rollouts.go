package httpapi

import (
	"net/http"
	"yunbian-xunhang/internal/app"
	"yunbian-xunhang/internal/domain"
)

func (s *Server) listRollouts(w http.ResponseWriter, r *http.Request) {
	farmID, err := queryID(r, "farm_id", "farm")
	if err != nil {
		writeError(w, err)
		return
	}
	values, err := s.app.ListRollouts(r.Context(), farmID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"items": values})
}
func (s *Server) getRollout(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id", "roll")
	if err != nil {
		writeError(w, err)
		return
	}
	value, commands, err := s.app.GetRollout(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"rollout": value, "commands": commands})
}
func (s *Server) createRollout(w http.ResponseWriter, r *http.Request) {
	var input struct {
		FarmID      domain.ID              `json:"farm_id"`
		VersionID   domain.ID              `json:"version_id"`
		Name        string                 `json:"name"`
		AutoAdvance bool                   `json:"auto_advance"`
		Selection   domain.TargetSelection `json:"selection"`
		Policy      domain.WavePolicy      `json:"policy"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, err)
		return
	}
	result, err := s.app.CreateRollout(r.Context(), app.CreateRolloutInput{FarmID: input.FarmID, VersionID: input.VersionID, Name: input.Name, Actor: actor(r), AutoAdvance: input.AutoAdvance, Selection: input.Selection, Policy: input.Policy})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 201, result)
}
func (s *Server) rolloutAction(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id", "roll")
	if err != nil {
		writeError(w, err)
		return
	}
	action := r.PathValue("action")
	var input struct {
		Reason string `json:"reason"`
	}
	if action != "start" && action != "advance" {
		if err := decodeJSON(w, r, &input); err != nil {
			writeError(w, err)
			return
		}
	}
	var value domain.Rollout
	switch action {
	case "start":
		value, err = s.app.StartRollout(r.Context(), id, actor(r), revision(r))
	case "pause":
		value, err = s.app.PauseRollout(r.Context(), id, actor(r), input.Reason, false, revision(r))
	case "resume":
		value, err = s.app.ResumeRollout(r.Context(), id, actor(r), revision(r))
	case "advance":
		value, err = s.app.AdvanceRollout(r.Context(), id, actor(r))
	case "rollback":
		value, err = s.app.RollbackRollout(r.Context(), id, actor(r), input.Reason)
	default:
		writeJSON(w, 404, errorEnvelope{Error: errorBody{Code: "not_found", Message: "发布操作不存在"}})
		return
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, value)
}
