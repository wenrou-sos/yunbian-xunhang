package gateway

import (
	"context"
	"errors"
	"sync"
	"yunbian-xunhang/internal/domain"
)

type Simulator struct {
	mu        sync.Mutex
	outcomes  map[domain.ID][]Result
	delivered map[string]Result
}

func NewSimulator() *Simulator {
	return &Simulator{outcomes: map[domain.ID][]Result{}, delivered: map[string]Result{}}
}
func (s *Simulator) Queue(deviceID domain.ID, results ...Result) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.outcomes[deviceID] = append(s.outcomes[deviceID], results...)
}
func (s *Simulator) Send(ctx context.Context, command domain.Command) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if existing, ok := s.delivered[command.IdempotencyKey]; ok {
		return existing, nil
	}
	result := Result{Accepted: true, Code: "accepted", Message: "设备网关已接收"}
	if queue := s.outcomes[command.DeviceID]; len(queue) > 0 {
		result = queue[0]
		s.outcomes[command.DeviceID] = queue[1:]
	}
	if result.Code == "transport_error" {
		return Result{}, errors.New(result.Message)
	}
	if result.Accepted || !result.Retryable {
		s.delivered[command.IdempotencyKey] = result
	}
	return result, nil
}
