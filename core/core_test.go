package core

import (
	"context"
	"errors"
	"testing"
)

func contactModel() ModelDefinition {
	return ModelDefinition{
		Name: "contacts.contact",
		Fields: []FieldDefinition{
			{Name: "name", Type: FieldTypeString, Required: true},
			{Name: "age", Type: FieldTypeInteger},
			{Name: "active", Type: FieldTypeBoolean},
		},
	}
}

func TestRegistryRegisterAndLookup(t *testing.T) {
	registry := NewRegistry()
	if err := registry.Register(contactModel()); err != nil {
		t.Fatal(err)
	}
	got, ok := registry.Model("contacts.contact")
	if !ok || got.Name != "contacts.contact" {
		t.Fatalf("unexpected lookup: %#v, %v", got, ok)
	}
	if err := registry.Register(contactModel()); err == nil {
		t.Fatal("expected duplicate registration error")
	}
}

func TestRegistryReturnsDefensiveFieldCopy(t *testing.T) {
	registry := NewRegistry()
	model := contactModel()
	if err := registry.Register(model); err != nil {
		t.Fatal(err)
	}
	got, _ := registry.Model(model.Name)
	got.Fields[0].Name = "mutated"
	again, _ := registry.Model(model.Name)
	if again.Fields[0].Name != "name" {
		t.Fatal("registry state was mutated through returned metadata")
	}
}

func TestValidateAcceptsValidRecord(t *testing.T) {
	values := map[string]any{"name": "Ada", "age": 37, "active": true}
	if err := Validate(contactModel(), values); err != nil {
		t.Fatal(err)
	}
}

func TestValidateRejectsMissingRequiredField(t *testing.T) {
	if err := Validate(contactModel(), map[string]any{"age": 37}); err == nil {
		t.Fatal("expected required field error")
	}
}

func TestValidateRejectsUnknownFieldAndWrongType(t *testing.T) {
	if err := Validate(contactModel(), map[string]any{"name": "Ada", "unknown": "x"}); err == nil {
		t.Fatal("expected unknown field error")
	}
	if err := Validate(contactModel(), map[string]any{"name": "Ada", "age": "old"}); err == nil {
		t.Fatal("expected type error")
	}
}

func TestHooksRunInOrderAndStopOnError(t *testing.T) {
	registry := NewHookRegistry()
	calls := 0
	_ = registry.Register(BeforeCreate, func(context.Context, map[string]any) error {
		calls++
		return nil
	})
	_ = registry.Register(BeforeCreate, func(context.Context, map[string]any) error {
		calls++
		return errors.New("blocked")
	})
	_ = registry.Register(BeforeCreate, func(context.Context, map[string]any) error {
		calls++
		return nil
	})

	err := registry.Run(context.Background(), BeforeCreate, map[string]any{})
	if err == nil || calls != 2 {
		t.Fatalf("expected stop after second hook; calls=%d err=%v", calls, err)
	}
}
