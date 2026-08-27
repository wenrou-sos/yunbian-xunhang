package app

import (
	"context"
	"yunbian-xunhang/internal/domain"
	"yunbian-xunhang/internal/store"
)

func (a *App) AuditEvents(ctx context.Context, farmID domain.ID, limit int) ([]domain.AuditEvent, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	var result []domain.AuditEvent
	err := a.Repo.View(ctx, func(view store.View) error { result = store.AuditByFarm(view.State(), farmID, limit); return nil })
	return result, err
}
func (a *App) Ready(ctx context.Context) error {
	return a.Repo.View(ctx, func(view store.View) error { return store.ValidateIntegrity(view.State()) })
}
