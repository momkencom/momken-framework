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

// ModuleLifecycle connects module-specific services and startup/shutdown hooks
// to the application lifecycle. Manifest loading remains owned by ModuleManager.
type ModuleLifecycle interface {
	Name() string
	Register(*Container) error
	Boot(context.Context, *Application) error
}

type ModuleShutdown interface {
	Shutdown(context.Context) error
}

type Application struct {
	Container     *Container
	Config        *Config
	Modules       *ModuleManager
	Events        *EventDispatcher
	Commands      *CommandBus
	Scheduler     *Scheduler
	Extensions    *ExtensionRegistry
	Plugins       *PluginManager
	mu            sync.Mutex
	state         ApplicationState
	providers     []ServiceProvider
	booted        []ServiceProvider
	modules       []ModuleLifecycle
	bootedModules []ModuleLifecycle
}

func NewApplication(config *Config, registry *Registry) *Application {
	if config == nil {
		config = NewConfig(nil)
	}
	if registry == nil {
		registry = NewRegistry()
	}
	app := &Application{
		Container:  NewContainer(),
		Config:     config,
		Modules:    NewModuleManager(registry),
		Events:     NewEventDispatcher(),
		Commands:   NewCommandBus(),
		Scheduler:  NewScheduler(),
		Extensions: NewExtensionRegistry(),
		state:      ApplicationNew,
	}
	app.Plugins = NewPluginManager(app.Extensions)
	return app
}

func (a *Application) State() ApplicationState {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.state
}

func (a *Application) AddProvider(provider ServiceProvider) error {
	if provider == nil {
		return fmt.Errorf("service provider cannot be nil")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.state != ApplicationNew {
		return fmt.Errorf("providers can only be added before bootstrap")
	}
	a.providers = append(a.providers, provider)
	return nil
}

func (a *Application) AddModule(module ModuleLifecycle) error {
	if module == nil {
		return fmt.Errorf("module cannot be nil")
	}
	if module.Name() == "" {
		return fmt.Errorf("module name is required")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.state != ApplicationNew {
		return fmt.Errorf("modules can only be added before bootstrap")
	}
	for _, existing := range a.modules {
		if existing.Name() == module.Name() {
			return fmt.Errorf("module %q is already registered", module.Name())
		}
	}
	a.modules = append(a.modules, module)
	return nil
}

func (a *Application) Bootstrap(ctx context.Context) error {
	a.mu.Lock()
	if a.state != ApplicationNew {
		state := a.state
		a.mu.Unlock()
		return fmt.Errorf("application cannot bootstrap from state %d", state)
	}
	a.state = ApplicationBooting
	providers := append([]ServiceProvider(nil), a.providers...)
	modules := append([]ModuleLifecycle(nil), a.modules...)
	a.mu.Unlock()

	for _, provider := range providers {
		if err := provider.Register(a.Container); err != nil {
			_ = a.shutdownBooted(context.Background())
			return fmt.Errorf("register provider %T: %w", provider, err)
		}
	}
	for _, module := range modules {
		if err := module.Register(a.Container); err != nil {
			_ = a.shutdownBooted(context.Background())
			return fmt.Errorf("register module %q: %w", module.Name(), err)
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
	for _, module := range modules {
		if err := module.Boot(ctx, a); err != nil {
			_ = a.shutdownBooted(context.Background())
			return fmt.Errorf("boot module %q: %w", module.Name(), err)
		}
		a.mu.Lock()
		a.bootedModules = append(a.bootedModules, module)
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
	modules := append([]ModuleLifecycle(nil), a.bootedModules...)
	a.booted = nil
	a.bootedModules = nil
	a.mu.Unlock()
	var result error
	for i := len(modules) - 1; i >= 0; i-- {
		if module, ok := modules[i].(ModuleShutdown); ok {
			if err := module.Shutdown(ctx); err != nil {
				result = errors.Join(result, fmt.Errorf("shutdown module %q: %w", modules[i].Name(), err))
			}
		}
	}
	for i := len(booted) - 1; i >= 0; i-- {
		if provider, ok := booted[i].(ShutdownProvider); ok {
			if err := provider.Shutdown(ctx); err != nil {
				result = errors.Join(result, fmt.Errorf("shutdown provider %T: %w", booted[i], err))
			}
		}
	}
	a.mu.Lock()
	a.state = ApplicationStopped
	a.mu.Unlock()
	return result
}
