package core

import (
	"fmt"
	"sort"
	"strings"
)

// ModuleManifest declares a module and the modules it depends on.
type ModuleManifest struct {
	Name         string            `json:"name"`
	Version      string            `json:"version"`
	Description  string            `json:"description,omitempty"`
	Dependencies []string          `json:"dependencies,omitempty"`
	Models       []ModelDefinition `json:"models,omitempty"`
}

// ResolveModules validates manifests and returns a deterministic dependency-first order.
func ResolveModules(manifests []ModuleManifest) ([]ModuleManifest, error) {
	byName := make(map[string]ModuleManifest, len(manifests))
	for _, manifest := range manifests {
		name := strings.TrimSpace(manifest.Name)
		if name == "" {
			return nil, fmt.Errorf("module name is required")
		}
		if strings.TrimSpace(manifest.Version) == "" {
			return nil, fmt.Errorf("module %q: version is required", name)
		}
		if _, exists := byName[name]; exists {
			return nil, fmt.Errorf("duplicate module %q", name)
		}
		manifest.Name = name
		manifest.Dependencies = append([]string(nil), manifest.Dependencies...)
		manifest.Models = append([]ModelDefinition(nil), manifest.Models...)
		byName[name] = manifest
	}

	for name, manifest := range byName {
		for _, dependency := range manifest.Dependencies {
			if _, exists := byName[dependency]; !exists {
				return nil, fmt.Errorf("module %q depends on missing module %q", name, dependency)
			}
			if dependency == name {
				return nil, fmt.Errorf("module %q cannot depend on itself", name)
			}
		}
	}

	names := make([]string, 0, len(byName))
	for name := range byName {
		names = append(names, name)
	}
	sort.Strings(names)

	state := make(map[string]uint8, len(byName))
	ordered := make([]ModuleManifest, 0, len(byName))
	var visit func(string) error
	visit = func(name string) error {
		switch state[name] {
		case 1:
			return fmt.Errorf("module dependency cycle detected at %q", name)
		case 2:
			return nil
		}
		state[name] = 1
		dependencies := append([]string(nil), byName[name].Dependencies...)
		sort.Strings(dependencies)
		for _, dependency := range dependencies {
			if err := visit(dependency); err != nil {
				return err
			}
		}
		state[name] = 2
		ordered = append(ordered, byName[name])
		return nil
	}

	for _, name := range names {
		if err := visit(name); err != nil {
			return nil, err
		}
	}
	return ordered, nil
}
