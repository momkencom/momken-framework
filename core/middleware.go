package core

import (
	"context"
	"fmt"
)

type Handler func(context.Context, any) (any, error)
type Middleware func(Handler) Handler

// ChainMiddleware applies middleware in declaration order (first is outermost).
func ChainMiddleware(handler Handler, middleware ...Middleware) (Handler, error) {
	if handler == nil {
		return nil, fmt.Errorf("handler cannot be nil")
	}
	for i := len(middleware) - 1; i >= 0; i-- {
		if middleware[i] == nil {
			return nil, fmt.Errorf("middleware %d is nil", i)
		}
		handler = middleware[i](handler)
		if handler == nil {
			return nil, fmt.Errorf("middleware %d returned a nil handler", i)
		}
	}
	return handler, nil
}

type Pipeline struct {
	handler Handler
}

func NewPipeline(handler Handler, middleware ...Middleware) (*Pipeline, error) {
	chained, err := ChainMiddleware(handler, middleware...)
	if err != nil {
		return nil, err
	}
	return &Pipeline{handler: chained}, nil
}

func (p *Pipeline) Execute(ctx context.Context, input any) (any, error) {
	if p == nil || p.handler == nil {
		return nil, fmt.Errorf("pipeline is not configured")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return p.handler(ctx, input)
}
