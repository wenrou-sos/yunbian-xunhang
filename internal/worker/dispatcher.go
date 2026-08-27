package worker

import (
	"context"
	"fmt"
)

func (m *Manager) dispatch(ctx context.Context) error {
	count, err := m.app.DispatchCommands(ctx, "dispatcher-main", 20)
	if err != nil {
		return err
	}
	if count > 0 {
		m.logger.Info("设备命令已派发", "count", count)
	}
	return nil
}
func workerID(index int) string { return fmt.Sprintf("dispatcher-%02d", index) }
