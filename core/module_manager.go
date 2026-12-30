package core

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

// ModuleManager loads module manifests and registers their model metadata.
type ModuleManager struct {
	mu       sync.RWMutex
	registry *Registry
	loaded   map[string]ModuleManifest
}

func NewModuleManager(registry *Registry) *ModuleManager {
	if registry == nil {
		registry = NewRegistry()
	}
	return &ModuleManager{
		registry: registry,
		loaded:   make(map[string]ModuleManifest),
	}
}

// Load validates a module batch, resolves dependencies (including previously
// loaded modules), and atomically registers all models from newly loaded modules.
// A failed load leaves both the model registry and loaded-module state unchanged.
func (m *ModuleManager) Load(manifests []ModuleManifest) ([]ModuleManifest, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	combined := make([]ModuleManifest, 0, len(m.loaded)+len(manifests))
	for _, manifest := range m.loaded {
		combined = append(combined, cloneModuleManifest(manifest))
	}
	for _, manifest := range manifests {
		if _, exists := m.loaded[strings.TrimSpace(manifest.Name)]; exists {
			return nil, fmt.Errorf("module %q is already loaded", strings.TrimSpace(manifest.Name))
		}
		combined = append(combined, cloneModuleManifest(manifest))
	}

	ordered, err := ResolveModules(combined)
	if err != nil {
		return nil, fmt.Errorf("resolve modules: %w", err)
	}

	newModules := make([]ModuleManifest, 0, len(manifests))
	models := make([]ModelDefinition, 0)
	for _, manifest := range ordered {
		if _, exists := m.loaded[manifest.Name]; exists {
			continue
		}
		for _, model := range manifest.Models {
			if !strings.HasPrefix(model.Name, manifest.Name+".") {
				return nil, fmt.Errorf("module %q cannot register model %q outside its namespace", manifest.Name, model.Name)
			}
			if err := model.ValidateDefinition(); err != nil {
				return nil, fmt.Errorf("module %q model %q: %w", manifest.Name, model.Name, err)
			}
			models = append(models, model)
		}
		newModules = append(newModules, manifest)
	}

	if err := m.registry.RegisterMany(models); err != nil {
		return nil, fmt.Errorf("register module models: %w", err)
	}
	for _, manifest := range newModules {
		m.loaded[manifest.Name] = cloneModuleManifest(manifest)
	}
	return cloneModuleManifests(newModules), nil
}

// LoadedModules returns a stable, name-sorted snapshot of loaded manifests.
func (m *ModuleManager) LoadedModules() []ModuleManifest {
	m.mu.RLock()
	defer m.mu.RUnlock()
	names := make([]string, 0, len(m.loaded))
	for name := range m.loaded {
		names = append(names, name)
	}
	sort.Strings(names)
	result := make([]ModuleManifest, 0, len(names))
	for _, name := range names {
		result = append(result, cloneModuleManifest(m.loaded[name]))
	}
	return result
}

func cloneModuleManifest(manifest ModuleManifest) ModuleManifest {
	manifest.Dependencies = append([]string(nil), manifest.Dependencies...)
	manifest.Models = cloneModelDefinitions(manifest.Models)
	return manifest
}

func cloneModuleManifests(manifests []ModuleManifest) []ModuleManifest {
	result := make([]ModuleManifest, len(manifests))
	for i, manifest := range manifests {
		result[i] = cloneModuleManifest(manifest)
	}
	return result
}

func cloneModelDefinitions(models []ModelDefinition) []ModelDefinition {
	result := make([]ModelDefinition, len(models))
	for i, model := range models {
		result[i] = cloneModelDefinition(model)
	}
	return result
}
