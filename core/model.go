package core

import (
	"fmt"
	"strings"
)

// ModelDefinition is the metadata contract registered by a module.
type ModelDefinition struct {
	Name        string            `json:"name"`
	Description string            `json:"description,omitempty"`
	Fields      []FieldDefinition `json:"fields"`
}

func (m ModelDefinition) ValidateDefinition() error {
	if strings.TrimSpace(m.Name) == "" || !strings.Contains(m.Name, ".") {
		return fmt.Errorf("model name must use the module.model form")
	}
	if len(m.Fields) == 0 {
		return fmt.Errorf("model %q must define at least one field", m.Name)
	}
	seen := make(map[string]struct{}, len(m.Fields))
	for _, field := range m.Fields {
		if err := field.ValidateDefinition(); err != nil {
			return fmt.Errorf("model %q: %w", m.Name, err)
		}
		if _, ok := seen[field.Name]; ok {
			return fmt.Errorf("model %q contains duplicate field %q", m.Name, field.Name)
		}
		seen[field.Name] = struct{}{}
	}
	return nil
}
