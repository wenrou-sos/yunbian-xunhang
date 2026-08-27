package worker

import (
	"context"
	"log/slog"
	"sync"
	"time"
	"yunbian-xunhang/internal/app"
)

type Manager struct {
	app      *app.App
	interval time.Duration
	logger   *slog.Logger
	wg       sync.WaitGroup
}

func NewManager(application *app.App, interval time.Duration, logger *slog.Logger) *Manager {
	return &Manager{app: application, interval: interval, logger: logger}
}
func (m *Manager) Start(ctx context.Context) {
	m.wg.Add(4)
	go m.run(ctx, "命令派发", m.dispatch)
	go m.run(ctx, "漂移扫描", m.reconcile)
	go m.run(ctx, "设备状态", m.offline)
	go m.run(ctx, "灌溉调度", m.schedules)
}
func (m *Manager) Wait() { m.wg.Wait() }
func (m *Manager) run(ctx context.Context, name string, operation func(context.Context) error) {
	defer m.wg.Done()
	ticker := time.NewTicker(m.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := operation(ctx); err != nil && ctx.Err() == nil {
				m.logger.Error("后台任务失败", "worker", name, "error", err)
			}
		}
	}
}
