package app

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"yunbian-xunhang/internal/clock"
	"yunbian-xunhang/internal/domain"
	"yunbian-xunhang/internal/gateway"
	"yunbian-xunhang/internal/store"
)

func TestFieldScopedWeatherProtectsRolloutAndSchedule(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 4, 1, 8, 0, 0, 0, time.UTC)
	repo := store.NewMemoryRepository(store.NewState(), nil)
	application := New(repo, clock.NewFixed(now), gateway.NewSimulator(), slog.New(slog.NewTextHandler(io.Discard, nil)))
	seed, err := application.SeedDemo(ctx)
	if err != nil {
		t.Fatal(err)
	}
	rollout, _, err := application.GetRollout(ctx, seed.RolloutID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := application.StartRollout(ctx, rollout.ID, "发布管理员", rollout.Revision); err != nil {
		t.Fatal(err)
	}
	schedule, err := domain.NewSchedule(seed.FarmID, seed.FieldIDs[0], seed.VersionID, "雨天保护计划", "Asia/Shanghai", []time.Weekday{time.Wednesday}, 16*60, "2026-04-01", "", now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := application.CreateSchedule(ctx, schedule, "调度管理员"); err != nil {
		t.Fatal(err)
	}
	event, err := domain.NewWeatherEvent(seed.FarmID, []domain.ID{seed.FieldIDs[0]}, domain.WeatherHeavyRain, domain.SeverityWarning, "forecast:field-scope:20260401", now.Add(-time.Hour), now.Add(time.Hour), now.Add(-time.Minute), now)
	if err != nil {
		t.Fatal(err)
	}
	event.RainfallMM = 30
	_, paused, err := application.RecordWeather(ctx, event, "天气适配器")
	if err != nil {
		t.Fatal(err)
	}
	if paused != 1 {
		t.Errorf("paused rollouts = %d, want 1", paused)
	}
	current, _, err := application.GetRollout(ctx, seed.RolloutID)
	if err != nil {
		t.Fatal(err)
	}
	if current.Status != domain.RolloutPausedWeather {
		t.Errorf("rollout status = %s, want %s", current.Status, domain.RolloutPausedWeather)
	}
	dispatched, skipped, err := application.RunDueSchedules(ctx, 2*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if dispatched != 0 || skipped != 1 {
		t.Errorf("schedule result dispatched=%d skipped=%d, want dispatched=0 skipped=1", dispatched, skipped)
	}
}
