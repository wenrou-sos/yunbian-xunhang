package worker

import (
	"context"
	"time"
)

func (m *Manager) offline(ctx context.Context) error {
	count, err := m.app.MarkOfflineDevices(ctx, 5*time.Minute)
	if err != nil {
		return err
	}
	if count > 0 {
		m.logger.Warn("设备心跳超时", "count", count)
	}
	return nil
}
