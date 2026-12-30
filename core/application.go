package core

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

type ApplicationState uint8
const (
	ApplicationNew ApplicationState = iota
	ApplicationBooting
	ApplicationRunning
	ApplicationStopping
	ApplicationStopped
)

type Application struct {
	Container *Container
	Config *Config
	Modules *ModuleManager
	mu sync.Mutex
	state ApplicationState
	providers []ServiceProvider
	booted []ServiceProvider
}

func NewApplication(config *Config, registry *Registry) *Application {
	if config == nil { config = NewConfig(nil) }
	if registry == nil { registry = NewRegistry() }
	return &Application{
		Container: NewContainer(),
		Config: config,
		Modules: NewModuleManager(registry),
		state: ApplicationNew,
	}
}

func (a *Application) State() ApplicationState {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.state
}

func (a *Application) AddProvider(provider ServiceProvider) error {
	if provider == nil { return fmt.Errorf("service provider cannot be nil") }
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.state != ApplicationNew { return fmt.Errorf("providers can only be added before bootstrap") }
	a.providers = append(a.providers, provider)
	return nil
}

func (a *Application) Bootstrap(ctx context.Context) error {
	a.mu.Lock()
	if a.state != ApplicationNew {
		a.mu.Unlock()
		return fmt.Errorf("application cannot bootstrap from state %d", a.state)
	}
	a.state = ApplicationBooting
	providers := append([]ServiceProvider(nil), a.providers...)
	a.mu.Unlock()

	for _, provider := range providers {
		if err := provider.Register(a.Container); err != nil {
			_ = a.shutdownBooted(context.Background())
			return fmt.Errorf("register provider %T: %w", provider, err)
		}
	}
	for _, provider := range providers {
		if err := provider.Boot(ctx, a); err != nil {
			_ = a.shutdownBooted(context.Background())
			return fmt.Errorf("boot provider %T: %w", provider, err)
		}
		a.mu.Lock()
		a.booted = append(a.booted, provider)
		a.mu.Unlock()
	}
	a.mu.Lock()
	a.state = ApplicationRunning
	a.mu.Unlock()
	return nil
}

func (a *Application) Shutdown(ctx context.Context) error {
	a.mu.Lock()
	if a.state == ApplicationStopped {
		a.mu.Unlock()
		return nil
	}
	if a.state != ApplicationRunning {
		state := a.state
		a.mu.Unlock()
		return fmt.Errorf("application cannot shutdown from state %d", state)
	}
	a.state = ApplicationStopping
	a.mu.Unlock()
	return a.shutdownBooted(ctx)
}

func (a *Application) shutdownBooted(ctx context.Context) error {
	a.mu.Lock()
	booted := append([]ServiceProvider(nil), a.booted...)
	a.booted = nil
	a.mu.Unlock()
	var result error
	for i := len(booted)-1; i >= 0; i-- {
		if provider, ok := booted[i].(ShutdownProvider); ok {
			if err := provider.Shutdown(ctx); err != nil { result = errors.Join(result, fmt.Errorf("shutdown provider %T: %w", booted[i], err)) }
		}
	}
	a.mu.Lock()
	a.state = ApplicationStopped
	a.mu.Unlock()
	return result
}
