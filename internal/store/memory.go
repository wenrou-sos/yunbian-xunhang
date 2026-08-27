package store

import (
	"context"
	"encoding/json"
	"sync"
	"time"
)

type MemoryRepository struct {
	mu          sync.RWMutex
	state       *State
	persistence Persistence
	closed      bool
}

func NewMemoryRepository(initial *State, persistence Persistence) *MemoryRepository {
	if initial == nil {
		initial = NewState()
	}
	initial.Normalize()
	return &MemoryRepository{state: initial, persistence: persistence}
}

func Open(ctx context.Context, persistence Persistence) (*MemoryRepository, error) {
	state, err := persistence.Load(ctx)
	if err != nil {
		return nil, err
	}
	if state == nil {
		state = NewState()
	}
	if err := Migrate(state); err != nil {
		return nil, err
	}
	state.Normalize()
	return NewMemoryRepository(state, persistence), nil
}

func (r *MemoryRepository) View(ctx context.Context, fn func(View) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.closed {
		return ErrClosed
	}
	return fn(&stateView{state: r.state})
}

func (r *MemoryRepository) Update(ctx context.Context, fn func(Tx) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	// Hold the write lock across clone -> run -> persist -> swap so that each
	// transaction observes the result of every previously committed one. Releasing
	// the lock between cloning the working copy and swapping it back in allowed two
	// overlapping updates to both start from the same base state and have the later
	// commit silently discard the earlier one — a lost update that also escaped the
	// persisted snapshot.
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return ErrClosed
	}
	copyState, err := cloneState(r.state)
	if err != nil {
		return err
	}
	transaction := &stateTx{stateView{state: copyState}}
	if err := fn(transaction); err != nil {
		return err
	}
	copyState.PrepareCommit(time.Now())
	if r.persistence != nil {
		if err := r.persistence.Save(ctx, copyState); err != nil {
			return err
		}
	}
	r.state = copyState
	return nil
}

func (r *MemoryRepository) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil
	}
	r.closed = true
	return nil
}

func cloneState(source *State) (*State, error) {
	payload, err := json.Marshal(source)
	if err != nil {
		return nil, err
	}
	var target State
	if err := json.Unmarshal(payload, &target); err != nil {
		return nil, err
	}
	target.Normalize()
	return &target, nil
}
