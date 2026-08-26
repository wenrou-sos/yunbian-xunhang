package worker

import "context"

func (m *Manager) reconcile(ctx context.Context) error {
	created, updated, err := m.app.ScanDrifts(ctx)
	if err != nil {
		return err
	}
	if created+updated > 0 {
		m.logger.Info("设备漂移扫描完成", "created", created, "updated", updated)
	}
	return nil
}
