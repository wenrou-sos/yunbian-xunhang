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

func TestAcceptedFlowReportsAccumulateForDailyBudget(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 4, 1, 8, 0, 0, 0, time.UTC)
	repository := store.NewMemoryRepository(store.NewState(), nil)
	application := New(repository, clock.NewFixed(now), gateway.NewSimulator(), slog.New(slog.NewTextHandler(io.Discard, nil)))
	seed, err := application.SeedDemo(ctx)
	if err != nil {
		t.Fatal(err)
	}
	devices, err := application.ListDevices(ctx, seed.FarmID)
	if err != nil {
		t.Fatal(err)
	}
	device := devices[0]
	for index, liters := range []float64{720, 680} {
		observation, err := domain.NewObservation(seed.FarmID, device.FieldID, device.ID, uint64(index+2), now.Add(time.Duration(index)*time.Minute), now.Add(time.Duration(index)*time.Minute), 32, 18, 80, 0, liters)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := application.IngestObservation(ctx, observation); err != nil {
			t.Fatal(err)
		}
	}
	decision, err := application.EvaluateFieldBudget(ctx, device.FieldID, seed.VersionID, "2026-04-01", 1)
	if err != nil {
		t.Fatal(err)
	}
	if decision.ConsumedLiters != 1400 {
		t.Fatalf("consumed liters = %v, want 1400 from both accepted flow reports", decision.ConsumedLiters)
	}
	if decision.Allowed != true {
		t.Fatalf("expected a small request to remain allowed, decision=%+v", decision)
	}
}
