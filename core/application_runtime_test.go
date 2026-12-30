package core

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
)

type diLogger interface{ Log() string }
type testLogger struct{}

func (testLogger) Log() string { return "ok" }

type testRepository struct{ logger diLogger }
type testService struct{ repository *testRepository }

func TestContainerInjectsDependenciesAndSingleton(t *testing.T) {
	container := NewContainer()
	if err := container.RegisterValue(testLogger{}); err != nil {
		t.Fatal(err)
	}
	if err := container.Register(func(logger diLogger) *testRepository { return &testRepository{logger: logger} }, Singleton); err != nil {
		t.Fatal(err)
	}
	if err := container.Register(func(repository *testRepository) *testService { return &testService{repository: repository} }, Transient); err != nil {
		t.Fatal(err)
	}
	firstValue, err := container.Resolve((*testService)(nil))
	if err != nil {
		t.Fatal(err)
	}
	secondValue, err := container.Resolve((*testService)(nil))
	if err != nil {
		t.Fatal(err)
	}
	first, second := firstValue.(*testService), secondValue.(*testService)
	if first == second {
		t.Fatal("transient service should be recreated")
	}
	if first.repository != second.repository {
		t.Fatal("singleton dependency should be shared")
	}
	if first.repository.logger.Log() != "ok" {
		t.Fatal("interface dependency was not injected")
	}
}

func TestContainerDetectsCircularDependencies(t *testing.T) {
	type serviceA struct{}
	type serviceB struct{}
	container := NewContainer()
	if err := container.Register(func(*serviceB) *serviceA { return &serviceA{} }, Transient); err != nil {
		t.Fatal(err)
	}
	if err := container.Register(func(*serviceA) *serviceB { return &serviceB{} }, Transient); err != nil {
		t.Fatal(err)
	}
	if _, err := container.Resolve((*serviceA)(nil)); err == nil {
		t.Fatal("expected dependency cycle error")
	}
}

func TestContainerSingletonConcurrentResolution(t *testing.T) {
	type singleton struct{}
	container := NewContainer()
	var builds atomic.Int32
	if err := container.Register(func() *singleton { builds.Add(1); return &singleton{} }, Singleton); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := container.Resolve((*singleton)(nil)); err != nil {
				t.Errorf("resolve: %v", err)
			}
		}()
	}
	wg.Wait()
	if got := builds.Load(); got != 1 {
		t.Fatalf("singleton factory called %d times", got)
	}
}

func TestContainerRejectsInvalidFactory(t *testing.T) {
	if err := NewContainer().Register(42, Transient); err == nil {
		t.Fatal("expected invalid factory error")
	}
}

func TestConfigTypedValuesAndSnapshot(t *testing.T) {
	config := NewConfig(map[string]string{"http.port": "8080", "feature.enabled": "true"})
	port, err := config.Int("http.port", 80)
	if err != nil || port != 8080 {
		t.Fatalf("port=%d err=%v", port, err)
	}
	enabled, err := config.Bool("feature.enabled", false)
	if err != nil || !enabled {
		t.Fatalf("enabled=%v err=%v", enabled, err)
	}
	snapshot := config.Snapshot()
	snapshot["http.port"] = "1"
	if config.String("http.port") != "8080" {
		t.Fatal("snapshot mutated config")
	}
}

func TestConfigReportsInvalidTypedValue(t *testing.T) {
	if _, err := NewConfig(map[string]string{"port": "not-a-number"}).Int("port", 10); err == nil {
		t.Fatal("expected conversion error")
	}
}

type lifecycleRecorder struct {
	name         string
	events       *[]string
	failBoot     bool
	failShutdown bool
}

func (p *lifecycleRecorder) Register(*Container) error {
	*p.events = append(*p.events, "register:"+p.name)
	return nil
}
func (p *lifecycleRecorder) Boot(context.Context, *Application) error {
	*p.events = append(*p.events, "boot:"+p.name)
	if p.failBoot {
		return errors.New("boot failed")
	}
	return nil
}
func (p *lifecycleRecorder) Shutdown(context.Context) error {
	*p.events = append(*p.events, "shutdown:"+p.name)
	if p.failShutdown {
		return errors.New("shutdown failed")
	}
	return nil
}

type moduleRecorder struct{ lifecycleRecorder }

func (m *moduleRecorder) Name() string { return m.name }

func TestApplicationBootstrapAndReverseShutdown(t *testing.T) {
	var events []string
	app := NewApplication(NewConfig(nil), NewRegistry())
	provider := &lifecycleRecorder{name: "provider", events: &events}
	module := &moduleRecorder{lifecycleRecorder: lifecycleRecorder{name: "contacts", events: &events}}
	if err := app.AddProvider(provider); err != nil {
		t.Fatal(err)
	}
	if err := app.AddModule(module); err != nil {
		t.Fatal(err)
	}
	if err := app.Bootstrap(context.Background()); err != nil {
		t.Fatal(err)
	}
	if app.State() != ApplicationRunning {
		t.Fatalf("state=%v", app.State())
	}
	if err := app.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	if app.State() != ApplicationStopped {
		t.Fatalf("state=%v", app.State())
	}
	want := []string{"register:provider", "register:contacts", "boot:provider", "boot:contacts", "shutdown:contacts", "shutdown:provider"}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events=%v want=%v", events, want)
	}
}

func TestApplicationBootFailureRollsBackBootedProviders(t *testing.T) {
	var events []string
	app := NewApplication(nil, nil)
	first := &lifecycleRecorder{name: "first", events: &events}
	second := &lifecycleRecorder{name: "second", events: &events, failBoot: true}
	if err := app.AddProvider(first); err != nil {
		t.Fatal(err)
	}
	if err := app.AddProvider(second); err != nil {
		t.Fatal(err)
	}
	if err := app.Bootstrap(context.Background()); err == nil {
		t.Fatal("expected boot error")
	}
	if app.State() != ApplicationStopped {
		t.Fatalf("state=%v", app.State())
	}
	want := []string{"register:first", "register:second", "boot:first", "boot:second", "shutdown:first"}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events=%v want=%v", events, want)
	}
}

func TestApplicationRejectsLateRegistrationAndRepeatedBootstrap(t *testing.T) {
	app := NewApplication(nil, nil)
	if err := app.Bootstrap(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := app.AddProvider(ProviderFuncs{}); err == nil {
		t.Fatal("expected late provider rejection")
	}
	if err := app.Bootstrap(context.Background()); err == nil {
		t.Fatal("expected repeated bootstrap rejection")
	}
	if err := app.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
}
