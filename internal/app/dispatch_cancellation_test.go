package app

import (
	"context"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"
	"yunbian-xunhang/internal/clock"
	"yunbian-xunhang/internal/domain"
	"yunbian-xunhang/internal/gateway"
	"yunbian-xunhang/internal/store"
)

type cancelAfterFirstGateway struct {
	mu        sync.Mutex
	cancel    context.CancelFunc
	delivered []domain.ID
}

func (g *cancelAfterFirstGateway) Send(ctx context.Context, command domain.Command) (gateway.Result, error) {
	if err := ctx.Err(); err != nil {
		return gateway.Result{}, err
	}
	g.mu.Lock()
	g.delivered = append(g.delivered, command.ID)
	first := len(g.delivered) == 1
	g.mu.Unlock()
	if first {
		g.cancel()
	}
	return gateway.Result{Accepted: true}, nil
}

func TestDispatchStopsAfterCancellation(t *testing.T) {
	now := time.Date(2026, 8, 27, 3, 0, 0, 0, time.UTC)
	state := store.NewState()
	for index, deviceID := range []domain.ID{"device-first", "device-second"} {
		command, err := domain.NewCommand("farm-main", deviceID, domain.CommandApply, "dispatch-cancel-command-"+deviceID.String(), now.Add(time.Duration(index)*time.Second))
		if err != nil {
			t.Fatal(err)
		}
		state.Commands[command.ID] = command
	}

	ctx, cancel := context.WithCancel(context.Background())
	deviceGateway := &cancelAfterFirstGateway{cancel: cancel}
	application := New(store.NewMemoryRepository(state, nil), clock.NewFixed(now.Add(time.Minute)), deviceGateway, slog.New(slog.NewTextHandler(io.Discard, nil)))

	_, err := application.DispatchCommands(ctx, "shutdown-worker", 10)
	if err != nil && err != context.Canceled {
		t.Fatalf("dispatch error = %v", err)
	}
	deviceGateway.mu.Lock()
	delivered := append([]domain.ID(nil), deviceGateway.delivered...)
	deviceGateway.mu.Unlock()
	if len(delivered) != 1 {
		t.Fatalf("delivered %d commands after cancellation, want 1: %v", len(delivered), delivered)
	}
}
