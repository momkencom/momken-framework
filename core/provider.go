package core

import "context"

type ServiceProvider interface {
	Register(*Container) error
	Boot(context.Context, *Application) error
}

type ShutdownProvider interface {
	Shutdown(context.Context) error
}

type ProviderFuncs struct {
	RegisterFunc func(*Container) error
	BootFunc     func(context.Context, *Application) error
	ShutdownFunc func(context.Context) error
}

func (p ProviderFuncs) Register(c *Container) error {
	if p.RegisterFunc != nil {
		return p.RegisterFunc(c)
	}
	return nil
}

func (p ProviderFuncs) Boot(ctx context.Context, app *Application) error {
	if p.BootFunc != nil {
		return p.BootFunc(ctx, app)
	}
	return nil
}

func (p ProviderFuncs) Shutdown(ctx context.Context) error {
	if p.ShutdownFunc != nil {
		return p.ShutdownFunc(ctx)
	}
	return nil
}
