package core

import (
	"fmt"
	"reflect"
	"sync"
)

type Lifetime uint8

const (
	Transient Lifetime = iota
	Singleton
)

type serviceEntry struct {
	factory  ServiceFactory
	lifetime Lifetime
	once     sync.Once
	value    any
	err      error
}

type ServiceFactory func(*Container) (any, error)

type resolverState struct {
	parent *Container
	stack  map[reflect.Type]bool
}

type Container struct {
	mu       sync.RWMutex
	entries  map[reflect.Type]*serviceEntry
	values   map[reflect.Type]any
	resolver *resolverState
}

func NewContainer() *Container {
	return &Container{entries: make(map[reflect.Type]*serviceEntry), values: make(map[reflect.Type]any)}
}

func (c *Container) RegisterValue(value any) error {
	if value == nil || isNilValue(reflect.ValueOf(value)) {
		return fmt.Errorf("service value cannot be nil")
	}
	t := reflect.TypeOf(value)
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.entries[t]; ok {
		return fmt.Errorf("service %v is already registered", t)
	}
	if _, ok := c.values[t]; ok {
		return fmt.Errorf("service %v is already registered", t)
	}
	c.values[t] = value
	return nil
}

func (c *Container) Register(factory any, lifetime Lifetime) error {
	if factory == nil {
		return fmt.Errorf("service factory cannot be nil")
	}
	if lifetime != Transient && lifetime != Singleton {
		return fmt.Errorf("unsupported service lifetime %d", lifetime)
	}
	fn := reflect.ValueOf(factory)
	ft := fn.Type()
	if ft.Kind() != reflect.Func || ft.IsVariadic() || ft.NumOut() < 1 || ft.NumOut() > 2 {
		return fmt.Errorf("factory must be a non-variadic function returning service and optional error")
	}
	if ft.NumOut() == 2 && !ft.Out(1).Implements(reflect.TypeOf((*error)(nil)).Elem()) {
		return fmt.Errorf("factory second return value must implement error")
	}
	resultType := ft.Out(0)
	entry := &serviceEntry{lifetime: lifetime}
	entry.factory = func(scope *Container) (any, error) {
		args := make([]reflect.Value, ft.NumIn())
		for i := 0; i < ft.NumIn(); i++ {
			dependency, err := scope.childResolve(ft.In(i))
			if err != nil {
				return nil, fmt.Errorf("resolve dependency %v for %v: %w", ft.In(i), resultType, err)
			}
			args[i] = reflect.ValueOf(dependency)
		}
		results := fn.Call(args)
		if len(results) == 2 {
			if errValue := results[1].Interface(); errValue != nil {
				return nil, errValue.(error)
			}
		}
		if !results[0].IsValid() || isNilValue(results[0]) {
			return nil, fmt.Errorf("factory returned nil service %v", resultType)
		}
		return results[0].Interface(), nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.entries[resultType]; ok {
		return fmt.Errorf("service %v is already registered", resultType)
	}
	if _, ok := c.values[resultType]; ok {
		return fmt.Errorf("service %v is already registered", resultType)
	}
	c.entries[resultType] = entry
	return nil
}

func (c *Container) Resolve(target any) (any, error) {
	if target == nil {
		return nil, fmt.Errorf("service target cannot be nil")
	}
	t := reflect.TypeOf(target)
	if t.Kind() == reflect.Ptr && t.Elem().Kind() == reflect.Interface {
		t = t.Elem()
	}
	return c.resolve(t, map[reflect.Type]bool{})
}

func (c *Container) Get(serviceType reflect.Type) (any, error) {
	if serviceType == nil {
		return nil, fmt.Errorf("service type cannot be nil")
	}
	return c.resolve(serviceType, map[reflect.Type]bool{})
}

func (c *Container) childResolve(t reflect.Type) (any, error) {
	if c.resolver != nil {
		return c.resolver.parent.resolve(t, c.resolver.stack)
	}
	return c.resolve(t, map[reflect.Type]bool{})
}

func (c *Container) resolve(t reflect.Type, stack map[reflect.Type]bool) (any, error) {
	if stack[t] {
		return nil, fmt.Errorf("dependency cycle detected for %v", t)
	}
	c.mu.RLock()
	value, hasValue := c.values[t]
	entry := c.entries[t]
	if !hasValue && entry == nil && t.Kind() == reflect.Interface {
		var matches []any
		for registeredType, candidate := range c.values {
			if registeredType.Implements(t) {
				matches = append(matches, candidate)
			}
		}
		for registeredType, candidate := range c.entries {
			if registeredType.Implements(t) {
				matches = append(matches, candidate)
			}
		}
		if len(matches) > 1 {
			c.mu.RUnlock()
			return nil, fmt.Errorf("multiple services implement %v; register an explicit binding", t)
		}
		if len(matches) == 1 {
			if candidate, ok := matches[0].(any); ok {
				if service, isEntry := candidate.(*serviceEntry); isEntry {
					entry = service
				} else {
					value, hasValue = candidate, true
				}
			}
		}
	}
	c.mu.RUnlock()
	if hasValue {
		return value, nil
	}
	if entry == nil {
		return nil, fmt.Errorf("service %v is not registered", t)
	}

	next := make(map[reflect.Type]bool, len(stack)+1)
	for key, active := range stack {
		next[key] = active
	}
	next[t] = true
	scope := &Container{resolver: &resolverState{parent: c, stack: next}}
	if entry.lifetime == Singleton {
		entry.once.Do(func() { entry.value, entry.err = entry.factory(scope) })
		return entry.value, entry.err
	}
	return entry.factory(scope)
}

func isNilValue(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
		return v.IsNil()
	}
	return false
}
