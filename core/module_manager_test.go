package core

import (
	"sync"
	"testing"
)

func TestModuleManagerLoadsDependenciesAndModels(t *testing.T) {
	registry := NewRegistry()
	manager := NewModuleManager(registry)
	loaded, err := manager.Load([]ModuleManifest{
		{
			Name: "sales", Version: "1.0.0", Dependencies: []string{"contacts"},
			Models: []ModelDefinition{
				{Name: "sales.order", Fields: []FieldDefinition{{Name: "number", Type: FieldTypeString, Required: true}}},
			},
		},
		{
			Name: "contacts", Version: "1.0.0",
			Models: []ModelDefinition{
				{Name: "contacts.contact", Fields: []FieldDefinition{{Name: "name", Type: FieldTypeString}}},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) != 2 || loaded[0].Name != "contacts" || loaded[1].Name != "sales" {
		t.Fatalf("unexpected load order: %#v", loaded)
	}
	if _, ok := registry.Model("contacts.contact"); !ok {
		t.Fatal("dependency model was not registered")
	}
	if _, ok := registry.Model("sales.order"); !ok {
		t.Fatal("module model was not registered")
	}
}

func TestModuleManagerLoadIsAtomicOnInvalidModel(t *testing.T) {
	registry := NewRegistry()
	manager := NewModuleManager(registry)
	_, err := manager.Load([]ModuleManifest{
		{
			Name: "contacts", Version: "1.0.0",
			Models: []ModelDefinition{
				{Name: "contacts.contact", Fields: []FieldDefinition{{Name: "name", Type: FieldTypeString}}},
				{Name: "contacts.invalid", Fields: []FieldDefinition{{Name: "bad", Type: "unsupported"}}},
			},
		},
	})
	if err == nil {
		t.Fatal("expected invalid model error")
	}
	if got := registry.ModelNames(); len(got) != 0 {
		t.Fatalf("partial registration occurred: %v", got)
	}
	if got := manager.LoadedModules(); len(got) != 0 {
		t.Fatalf("module marked loaded after failure: %v", got)
	}
}

func TestModuleManagerRejectsDuplicateLoadedModule(t *testing.T) {
	manager := NewModuleManager(NewRegistry())
	manifest := []ModuleManifest{{
		Name: "contacts", Version: "1.0.0",
		Models: []ModelDefinition{
			{Name: "contacts.contact", Fields: []FieldDefinition{{Name: "name", Type: FieldTypeString}}},
		},
	}}
	if _, err := manager.Load(manifest); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Load(manifest); err == nil {
		t.Fatal("expected duplicate loaded module error")
	}
}

func TestModuleManagerRequiresModelNamespaceToMatchModule(t *testing.T) {
	manager := NewModuleManager(NewRegistry())
	_, err := manager.Load([]ModuleManifest{{
		Name: "contacts", Version: "1.0.0",
		Models: []ModelDefinition{
			{Name: "sales.order", Fields: []FieldDefinition{{Name: "number", Type: FieldTypeString}}},
		},
	}})
	if err == nil {
		t.Fatal("expected namespace mismatch error")
	}
}

func TestModuleManagerDoesNotMarkLoadedWhenRegistryConflicts(t *testing.T) {
	registry := NewRegistry()
	if err := registry.Register(ModelDefinition{
		Name:   "contacts.contact",
		Fields: []FieldDefinition{{Name: "name", Type: FieldTypeString}},
	}); err != nil {
		t.Fatal(err)
	}
	manager := NewModuleManager(registry)
	_, err := manager.Load([]ModuleManifest{{
		Name: "contacts", Version: "1.0.0",
		Models: []ModelDefinition{
			{Name: "contacts.contact", Fields: []FieldDefinition{{Name: "name", Type: FieldTypeString}}},
		},
	}})
	if err == nil {
		t.Fatal("expected registry conflict")
	}
	if len(manager.LoadedModules()) != 0 {
		t.Fatal("failed module must not be marked loaded")
	}
}

func TestModuleManagerLoadsAgainstPreviouslyLoadedDependencies(t *testing.T) {
	manager := NewModuleManager(NewRegistry())
	if _, err := manager.Load([]ModuleManifest{{Name: "contacts", Version: "1.0.0"}}); err != nil {
		t.Fatal(err)
	}
	loaded, err := manager.Load([]ModuleManifest{{
		Name: "sales", Version: "1.0.0", Dependencies: []string{"contacts"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) != 1 || loaded[0].Name != "sales" {
		t.Fatalf("unexpected newly loaded modules: %#v", loaded)
	}
	if got := manager.LoadedModules(); len(got) != 2 {
		t.Fatalf("expected two loaded modules, got %d", len(got))
	}
}

func TestRegistryRegisterManyIsAtomic(t *testing.T) {
	registry := NewRegistry()
	err := registry.RegisterMany([]ModelDefinition{
		{Name: "contacts.contact", Fields: []FieldDefinition{{Name: "name", Type: FieldTypeString}}},
		{Name: "contacts.invalid", Fields: []FieldDefinition{{Name: "bad", Type: "unknown"}}},
	})
	if err == nil {
		t.Fatal("expected invalid batch error")
	}
	if got := registry.ModelNames(); len(got) != 0 {
		t.Fatalf("batch partially committed: %v", got)
	}
}

func TestRegistryRegisterManyRejectsDuplicateNamesWithinBatch(t *testing.T) {
	registry := NewRegistry()
	model := ModelDefinition{
		Name:   "contacts.contact",
		Fields: []FieldDefinition{{Name: "name", Type: FieldTypeString}},
	}
	if err := registry.RegisterMany([]ModelDefinition{model, model}); err == nil {
		t.Fatal("expected duplicate model error")
	}
	if len(registry.ModelNames()) != 0 {
		t.Fatal("duplicate batch must not mutate registry")
	}
}

func TestModuleManagerConcurrentLoadHasSingleWinner(t *testing.T) {
	manager := NewModuleManager(NewRegistry())
	manifest := []ModuleManifest{{Name: "contacts", Version: "1.0.0"}}
	const workers = 12
	var wg sync.WaitGroup
	var mu sync.Mutex
	successes := 0
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := manager.Load(manifest); err == nil {
				mu.Lock()
				successes++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if successes != 1 {
		t.Fatalf("expected exactly one successful load, got %d", successes)
	}
	if got := len(manager.LoadedModules()); got != 1 {
		t.Fatalf("expected one loaded module, got %d", got)
	}
}
