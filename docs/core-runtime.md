# Core Runtime: Dependency Injection and Application Lifecycle

The Core Runtime provides an explicit service container, configuration, service providers, module lifecycle hooks, and deterministic application bootstrap/shutdown.

## Service container

Services are registered by constructor output type. Constructor parameters are resolved recursively by type.

```go
container := core.NewContainer()
_ = container.RegisterValue(logger)
_ = container.Register(func(logger Logger) *UserService {
    return NewUserService(logger)
}, core.Singleton)

service, err := container.Resolve((*UserService)(nil))
```

Supported lifetimes:
- `Singleton`: constructed once, shared safely across concurrent resolutions.
- `Transient`: constructed for each resolution.

Interface dependencies are injected when exactly one registered concrete type implements the requested interface. Avoid registering multiple implementations for an interface until explicit named bindings are introduced. Circular dependencies and missing services return errors.

## Configuration

`Config` is a concurrency-safe key/value configuration store with typed getters and immutable snapshots. `ConfigFromEnv("APP")` reads environment variables with the prefix and maps underscore-separated names to dotted keys (for example `APP_HTTP_PORT` becomes `http.port`).

## Service providers

A `ServiceProvider` has two phases:
1. `Register`: bind services into the container.
2. `Boot`: perform startup work after all providers and modules have registered services.

Providers implementing `ShutdownProvider` receive shutdown callbacks in reverse boot order.

## Module lifecycle

Modules implement `ModuleLifecycle` with a stable name, registration, and boot hooks. Module registration occurs after provider registration; module boot occurs after provider boot. Modules implementing `ModuleShutdown` are stopped in reverse boot order.

Module metadata and model registration remain managed by `ModuleManager`; lifecycle hooks are attached to the application via `AddModule`.

## Application bootstrap

```go
app := core.NewApplication(core.ConfigFromEnv("APP"), core.NewRegistry())
_ = app.AddProvider(myProvider)
_ = app.AddModule(myModule)
if err := app.Bootstrap(ctx); err != nil { return err }
defer app.Shutdown(shutdownCtx)
```

Application state transitions are explicit: New -> Booting -> Running -> Stopping -> Stopped. A boot failure rolls back already booted components. Shutdown proceeds in reverse order and aggregates errors.

## Scope and limitations

This is the first runtime foundation. It deliberately avoids global service locators and automatic field injection. Named/qualified bindings, scoped lifetimes, decorators, asynchronous providers, and OS signal orchestration can be added when required by concrete use cases.


## Events and extensibility

Each application exposes an EventDispatcher, CommandBus, Scheduler, ExtensionRegistry, and PluginManager.

### Event dispatcher

Subscribers are synchronous and receive events in descending priority order. Equal priorities preserve registration order. Publishing uses a snapshot, so subscriptions changed during a publish affect the next publish. A subscriber error stops delivery and is wrapped with the event and subscription identifier.

```go
subscription, err := app.Events.Subscribe("account.created", 100, func(ctx context.Context, event core.Event) error {
    return sendWelcomeMessage(ctx, event.Payload)
})
if err != nil { return err }
defer app.Events.Unsubscribe(subscription)

if err := app.Events.Publish(ctx, core.Event{Name: "account.created", Payload: account}); err != nil {
    return err
}
```

### Middleware pipeline

Handler and Middleware compose request or command processing. The first middleware passed to NewPipeline is the outermost wrapper. Middleware is responsible for propagating context and errors.

### Command bus

Commands are dispatched by their concrete value type. Register one handler per command type; duplicate registrations and missing handlers return errors. The bus does not impose serialization or transport semantics.

### Scheduled tasks

The scheduler is deterministic and does not start background goroutines. The host invokes RunDue(ctx, now) from its own worker/ticker. Due tasks are claimed and run in timestamp/name order. A failed task is not automatically retried, while tasks not yet attempted are returned to the queue; retry policy belongs to the host or task implementation.

### Plugins and extension registry

Plugins implement Extension with a stable Name and a Register method. A plugin registers named values in the shared extension registry. Duplicate plugin names and extension keys are rejected. Each plugin registers against a staging registry, and its extensions are committed atomically only after registration succeeds. Plugin code is trusted in-process Go code; this API is not a sandbox for untrusted third-party binaries.

```go
type MetricsPlugin struct{}
func (MetricsPlugin) Name() string { return "metrics" }
func (MetricsPlugin) Register(r *core.ExtensionRegistry) error {
    return r.Register("metrics.provider", NewMetricsProvider())
}

if err := app.Plugins.Load(MetricsPlugin{}); err != nil { return err }
```

The event dispatcher is an in-process delivery mechanism, not a durable message broker. Persistence, retries, distributed delivery, cron parsing, and worker orchestration remain integration concerns for a hosting application.
