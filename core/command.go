package core

import (
	"context"
	"fmt"
	"reflect"
	"sync"
)

type CommandHandler func(context.Context, any) (any, error)

type CommandBus struct {
	mu       sync.RWMutex
	handlers map[reflect.Type]CommandHandler
}

func NewCommandBus() *CommandBus {
	return &CommandBus{handlers: make(map[reflect.Type]CommandHandler)}
}

func (b *CommandBus) Register(command any, handler CommandHandler) error {
	if command == nil {
		return fmt.Errorf("command prototype cannot be nil")
	}
	if handler == nil {
		return fmt.Errorf("command handler cannot be nil")
	}
	typ := reflect.TypeOf(command)
	if typ.Kind() == reflect.Ptr {
		return fmt.Errorf("command prototype must be a value, not a pointer")
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, exists := b.handlers[typ]; exists {
		return fmt.Errorf("handler for command %s is already registered", typ)
	}
	b.handlers[typ] = handler
	return nil
}

func (b *CommandBus) Dispatch(ctx context.Context, command any) (any, error) {
	if command == nil {
		return nil, fmt.Errorf("command cannot be nil")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	typ := reflect.TypeOf(command)
	b.mu.RLock()
	handler := b.handlers[typ]
	b.mu.RUnlock()
	if handler == nil {
		return nil, fmt.Errorf("no handler registered for command %s", typ)
	}
	result, err := handler(ctx, command)
	if err != nil {
		return nil, fmt.Errorf("handle command %s: %w", typ, err)
	}
	return result, nil
}
