package core

import (
	"testing"

	"github.com/momkencom/momken-framework/orm"
)

func TestORMModelMapsCoreMetadata(t *testing.T) {
	got, err := ORMModel(contactModel())
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "contacts.contact" || got.Table != "contacts_contact" {
		t.Fatalf("unexpected model: %#v", got)
	}
	if len(got.Fields) != 3 {
		t.Fatalf("got %d fields", len(got.Fields))
	}
	if got.Fields[0].Type != orm.FieldString || got.Fields[0].Nullable {
		t.Fatalf("required string not mapped: %#v", got.Fields[0])
	}
	if got.Fields[2].Type != orm.FieldBoolean {
		t.Fatalf("boolean not mapped: %#v", got.Fields[2])
	}
}

func TestRegisterORMModels(t *testing.T) {
	source, target := NewRegistry(), orm.NewRegistry()
	if err := source.Register(contactModel()); err != nil {
		t.Fatal(err)
	}
	if err := RegisterORMModels(source, target); err != nil {
		t.Fatal(err)
	}
	if _, ok := target.Get("contacts.contact"); !ok {
		t.Fatal("model not exported")
	}
	if err := RegisterORMModels(source, target); err == nil {
		t.Fatal("expected duplicate model error")
	}
}
