package corredor

import (
	"context"
	"errors"
	"sync"
)

type HandlerFunc func(context.Context, any) error

type Registry struct {
	mu       sync.RWMutex
	handlers map[string]HandlerFunc
}

func NewRegistry() *Registry {
	return &Registry{
		handlers: make(map[string]HandlerFunc),
	}
}

func (r *Registry) Register(name string, h HandlerFunc) error {
	if name == "" {
		return errors.New("cannot register a new task with an empty name")
	}

	if h == nil {
		return errors.New("task must have an handler")
	}

	r.mu.RLock()
	defer r.mu.Unlock()
	r.handlers[name] = h

	return nil
}

func (r *Registry) Enqueue(ctx context.Context, name string, p any) error {
	_ = ctx
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.handlers[name]; !ok {
		return errors.New("cannot found task with this name")
	}

	return ErrNotImplemented
}
