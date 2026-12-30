package core

import (
	"reflect"
	"testing"
)

func TestResolveModulesOrdersDependenciesFirst(t *testing.T) {
	ordered, err := ResolveModules([]ModuleManifest{
		{Name: "sales", Version: "0.1.0", Dependencies: []string{"contacts"}},
		{Name: "contacts", Version: "0.1.0"},
		{Name: "base", Version: "0.1.0"},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := []string{ordered[0].Name, ordered[1].Name, ordered[2].Name}
	want := []string{"base", "contacts", "sales"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got order %v, want %v", got, want)
	}
}

func TestResolveModulesRejectsMissingDependency(t *testing.T) {
	_, err := ResolveModules([]ModuleManifest{
		{Name: "sales", Version: "0.1.0", Dependencies: []string{"contacts"}},
	})
	if err == nil {
		t.Fatal("expected missing dependency error")
	}
}

func TestResolveModulesRejectsCycles(t *testing.T) {
	_, err := ResolveModules([]ModuleManifest{
		{Name: "sales", Version: "0.1.0", Dependencies: []string{"contacts"}},
		{Name: "contacts", Version: "0.1.0", Dependencies: []string{"sales"}},
	})
	if err == nil {
		t.Fatal("expected cycle error")
	}
}

func TestResolveModulesRejectsDuplicateNames(t *testing.T) {
	_, err := ResolveModules([]ModuleManifest{
		{Name: "base", Version: "0.1.0"},
		{Name: "base", Version: "0.2.0"},
	})
	if err == nil {
		t.Fatal("expected duplicate module error")
	}
}
