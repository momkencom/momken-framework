package core

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestEventDispatcherPriorityUnsubscribeAndFailure(t *testing.T) {
	dispatcher := NewEventDispatcher()
	var calls []string
	low, err := dispatcher.Subscribe("user.created", 1, func(context.Context, Event) error {
		calls = append(calls, "low")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = dispatcher.Subscribe("user.created", 10, func(context.Context, Event) error {
		calls = append(calls, "high")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := dispatcher.Publish(context.Background(), Event{Name: "user.created"}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(calls, []string{"high", "low"}) {
		t.Fatalf("calls=%v", calls)
	}
	if !dispatcher.Unsubscribe(low) || dispatcher.Unsubscribe(low) {
		t.Fatal("unsubscribe must succeed exactly once")
	}

	sentinel := errors.New("subscriber failed")
	_, err = dispatcher.Subscribe("broken", 0, func(context.Context, Event) error {
		return sentinel
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := dispatcher.Publish(context.Background(), Event{Name: "broken"}); !errors.Is(err, sentinel) {
		t.Fatalf("error=%v", err)
	}
}

func TestMiddlewarePipelineOrder(t *testing.T) {
	var calls []string
	wrap := func(name string) Middleware {
		return func(next Handler) Handler {
			return func(ctx context.Context, input any) (any, error) {
				calls = append(calls, name+":before")
				value, err := next(ctx, input)
				calls = append(calls, name+":after")
				return value, err
			}
		}
	}
	pipeline, err := NewPipeline(func(_ context.Context, input any) (any, error) {
		calls = append(calls, "handler")
		return input.(int) + 1, nil
	}, wrap("first"), wrap("second"))
	if err != nil {
		t.Fatal(err)
	}
	result, err := pipeline.Execute(context.Background(), 41)
	if err != nil || result != 42 {
		t.Fatalf("result=%v err=%v", result, err)
	}
	want := []string{"first:before", "second:before", "handler", "second:after", "first:after"}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("calls=%v want=%v", calls, want)
	}
}

type testCreateUser struct {
	Name string
}

func TestCommandBusDispatchAndDuplicateProtection(t *testing.T) {
	bus := NewCommandBus()
	if err := bus.Register(testCreateUser{}, func(_ context.Context, command any) (any, error) {
		return "created:" + command.(testCreateUser).Name, nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := bus.Register(testCreateUser{}, func(context.Context, any) (any, error) {
		return nil, nil
	}); err == nil {
		t.Fatal("expected duplicate registration error")
	}
	result, err := bus.Dispatch(context.Background(), testCreateUser{Name: "Ada"})
	if err != nil || result != "created:Ada" {
		t.Fatalf("result=%v err=%v", result, err)
	}
	if _, err := bus.Dispatch(context.Background(), struct{}{}); err == nil {
		t.Fatal("expected missing handler error")
	}
}

func TestSchedulerRunsDueTasksInStableOrder(t *testing.T) {
	scheduler := NewScheduler()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var calls []string
	tasks := []Task{
		{Name: "later", At: now.Add(time.Minute), Run: func(context.Context) error {
			calls = append(calls, "later")
			return nil
		}},
		{Name: "zeta", At: now, Run: func(context.Context) error {
			calls = append(calls, "zeta")
			return nil
		}},
		{Name: "alpha", At: now, Run: func(context.Context) error {
			calls = append(calls, "alpha")
			return nil
		}},
	}
	for _, task := range tasks {
		if err := scheduler.Schedule(task); err != nil {
			t.Fatal(err)
		}
	}
	if err := scheduler.RunDue(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(calls, []string{"alpha", "zeta"}) {
		t.Fatalf("calls=%v", calls)
	}
	if err := scheduler.RunDue(context.Background(), now.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(calls, []string{"alpha", "zeta", "later"}) {
		t.Fatalf("calls=%v", calls)
	}
}

type testPlugin struct {
	name  string
	key   string
	value string
}

func (p testPlugin) Name() string { return p.name }

func (p testPlugin) Register(registry *ExtensionRegistry) error {
	return registry.Register(p.key, p.value)
}

func TestPluginManagerRegistersExtensionsAndDefensiveLoadedList(t *testing.T) {
	registry := NewExtensionRegistry()
	manager := NewPluginManager(registry)
	if err := manager.Load(testPlugin{name: "audit", key: "audit.sink", value: "stdout"}); err != nil {
		t.Fatal(err)
	}
	if err := manager.Load(testPlugin{name: "audit", key: "other", value: "x"}); err == nil {
		t.Fatal("expected duplicate plugin error")
	}
	value, ok := registry.Get("audit.sink")
	if !ok || value != "stdout" {
		t.Fatalf("value=%v ok=%v", value, ok)
	}
	loaded := manager.Loaded()
	loaded[0] = "mutated"
	if manager.Loaded()[0] != "audit" {
		t.Fatal("loaded list must be defensive copy")
	}
}

func TestApplicationProvidesExtensibilityServices(t *testing.T) {
	app := NewApplication(nil, nil)
	if app.Events == nil || app.Commands == nil || app.Scheduler == nil || app.Extensions == nil || app.Plugins == nil {
		t.Fatal("application extensibility services must be initialized")
	}
}

func TestSchedulerRestoresTasksNotAttemptedAfterFailure(t *testing.T) {
	scheduler := NewScheduler()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	sentinel := errors.New("task failed")
	var calls []string
	tasks := []Task{
		{Name: "a-fails", At: now, Run: func(context.Context) error {
			calls = append(calls, "a-fails")
			return sentinel
		}},
		{Name: "b-pending", At: now, Run: func(context.Context) error {
			calls = append(calls, "b-pending")
			return nil
		}},
	}
	for _, task := range tasks {
		if err := scheduler.Schedule(task); err != nil {
			t.Fatal(err)
		}
	}
	if err := scheduler.RunDue(context.Background(), now); !errors.Is(err, sentinel) {
		t.Fatalf("error=%v", err)
	}
	if err := scheduler.RunDue(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(calls, []string{"a-fails", "b-pending"}) {
		t.Fatalf("calls=%v", calls)
	}
}

type failingPlugin struct{}

func (failingPlugin) Name() string { return "failing" }

func (failingPlugin) Register(registry *ExtensionRegistry) error {
	if err := registry.Register("partial.extension", "value"); err != nil {
		return err
	}
	return errors.New("plugin initialization failed")
}

func TestPluginLoadDoesNotPublishPartialExtensions(t *testing.T) {
	registry := NewExtensionRegistry()
	manager := NewPluginManager(registry)
	if err := manager.Load(failingPlugin{}); err == nil {
		t.Fatal("expected plugin initialization error")
	}
	if _, ok := registry.Get("partial.extension"); ok {
		t.Fatal("failed plugin must not publish partial extensions")
	}
	if len(manager.Loaded()) != 0 {
		t.Fatal("failed plugin must not be marked loaded")
	}
}
