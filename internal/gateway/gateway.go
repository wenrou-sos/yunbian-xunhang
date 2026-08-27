package gateway

import (
	"context"
	"yunbian-xunhang/internal/domain"
)

type Result struct {
	Accepted  bool
	Retryable bool
	Code      string
	Message   string
}
type Gateway interface {
	Send(context.Context, domain.Command) (Result, error)
}

func DetachedContext(ctx context.Context) context.Context {
	return context.WithoutCancel(ctx)
}
