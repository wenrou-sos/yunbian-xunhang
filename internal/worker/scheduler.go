package worker

import (
	"context"
	"time"
)

func (m *Manager) schedules(ctx context.Context) error {
	dispatched, skipped, err := m.app.RunDueSchedules(ctx, 2*time.Minute)
	if err != nil {
		return err
	}
	if dispatched+skipped > 0 {
		m.logger.Info("灌溉调度检查完成", "dispatched", dispatched, "skipped", skipped)
	}
	return nil
}
