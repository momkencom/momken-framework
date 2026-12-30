package core

import (
	"errors"
	"testing"
)

func TestModuleManagerLoadsDependenciesAndModels(t *testing.T) {
	registry := NewRegistry()
	manager := NewModuleManager(registry)
	loaded, err := manager.Load([]ModuleManifest{
		{Name: "sales", Version: "1.0.0", Dependencies: []string{"contacts"}, Models: []ModelDefinition{
			{Name: "sales.order", Fields: []FieldDefinition{{Name: "number", Type: FieldTypeString, Required: true}}},
		}},
		{Name: "contacts", Version: "1.0.0", Models: []ModelDefinition{
			{Name: "contacts.contact", Fields: []FieldDefinition{{Name: "name", Type: FieldTypeString}}},
		}},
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
		{Name: "contacts", Version: "1.0.0", Models: []ModelDefinition{
			{Name: "contacts.contact", Fields: []FieldDefinition{{Name: "name", Type: FieldTypeString}}},
			{Name: "contacts.invalid", Fields: []FieldDefinition{{Name: "bad", Type: "unsupported"}}},
		}},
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
	manifest := []ModuleManifest{{Name: "contacts", Version: "1.0.0", Models: []ModelDefinition{
		{Name: "contacts.contact", Fields: []FieldDefinition{{Name: "name", Type: FieldTypeString}}},
	}}}
	if _, err := manager.Load(manifest); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Load(manifest); err == nil {
		t.Fatal("expected duplicate loaded module error")
	}
}

func TestModuleManagerRequiresModelNamespaceToMatchModule(t *testing.T) {
	manager := NewModuleManager(NewRegistry())
	_, err := manager.Load([]ModuleManifest{{Name: "contacts", Version: "1.0.0", Models: []ModelDefinition{
		{Name: "sales.order", Fields: []FieldDefinition{{Name: "number", Type: FieldTypeString}}},
	}}})
	if err == nil {
		t.Fatal("expected namespace mismatch error")
	}
}

func TestModuleManagerDoesNotMarkLoadedWhenRegistryConflicts(t *testing.T) {
	registry := NewRegistry()
	if err := registry.Register(ModelDefinition{Name: "contacts.contact", Fields: []FieldDefinition{{Name: "name", Type: FieldTypeString}}}); err != nil {
		t.Fatal(err)
	}
	manager := NewModuleManager(registry)
	_, err := manager.Load([]ModuleManifest{{Name: "contacts", Version: "1.0.0", Models: []ModelDefinition{
		{Name: "contacts.contact", Fields: []FieldDefinition{{Name: "name", Type: FieldTypeString}}},
	}}})
	if err == nil {
		t.Fatal("expected registry conflict")
	}
	if len(manager.LoadedModules()) != 0 {
		t.Fatal("failed module must not be marked loaded")
	}
}

func TestModuleManagerPreservesWrappedErrors(t *testing.T) {
	manager := NewModuleManager(NewRegistry())
	sentinel := errors.New("sentinel")
	if err := manager.RegisterModuleValidator(func(ModuleManifest) error { return sentinel }); err != nil {
		t.Fatal(err)
	}
	_, err := manager.Load([]ModuleManifest{{Name: "contacts", Version: "1.0.0"}})
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected wrapped sentinel error, got %v", err)
	}
}
