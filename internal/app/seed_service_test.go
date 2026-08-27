package app

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"
	"yunbian-xunhang/internal/clock"
	"yunbian-xunhang/internal/gateway"
	"yunbian-xunhang/internal/store"
)

func TestSeedDemoCreatesOperationalScenario(t *testing.T) {
	repo := store.NewMemoryRepository(store.NewState(), nil)
	application := New(repo, clock.NewFixed(time.Date(2026, 4, 1, 8, 0, 0, 0, time.UTC)), gateway.NewSimulator(), slog.New(slog.NewTextHandler(io.Discard, nil)))
	seed, err := application.SeedDemo(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if seed.FarmID.Empty() || seed.RolloutID.Empty() {
		t.Fatalf("seed=%+v", seed)
	}
	devices, err := application.ListDevices(context.Background(), seed.FarmID)
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 12 {
		t.Fatalf("devices=%d", len(devices))
	}
	rollouts, err := application.ListRollouts(context.Background(), seed.FarmID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rollouts) != 1 || rollouts[0].Status != "ready" {
		t.Fatalf("rollouts=%v", rollouts)
	}
}
