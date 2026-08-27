package clock

import (
	"sync"
	"time"
)

type Clock interface{ Now() time.Time }
type Real struct{}

func (Real) Now() time.Time { return time.Now().UTC() }

type Fixed struct {
	mu      sync.RWMutex
	current time.Time
}

func NewFixed(value time.Time) *Fixed { return &Fixed{current: value.UTC()} }
func (f *Fixed) Now() time.Time       { f.mu.RLock(); defer f.mu.RUnlock(); return f.current }
func (f *Fixed) Set(value time.Time)  { f.mu.Lock(); f.current = value.UTC(); f.mu.Unlock() }
func (f *Fixed) Advance(duration time.Duration) {
	f.mu.Lock()
	f.current = f.current.Add(duration)
	f.mu.Unlock()
}
