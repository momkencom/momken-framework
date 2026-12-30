package core

import "fmt"

// FieldType identifies the value kind accepted by a model field.
type FieldType string

const (
	FieldTypeString  FieldType = "string"
	FieldTypeInteger FieldType = "integer"
	FieldTypeNumber  FieldType = "number"
	FieldTypeBoolean FieldType = "boolean"
	FieldTypeDate    FieldType = "date"
	FieldTypeJSON    FieldType = "json"
)

// FieldDefinition describes a field without binding the framework to a database.
type FieldDefinition struct {
	Name        string    `json:"name"`
	Type        FieldType `json:"type"`
	Required    bool      `json:"required,omitempty"`
	ReadOnly    bool      `json:"readOnly,omitempty"`
	Unique      bool      `json:"unique,omitempty"`
	Description string    `json:"description,omitempty"`
}

func (f FieldDefinition) ValidateDefinition() error {
	if f.Name == "" {
		return fmt.Errorf("field name is required")
	}
	switch f.Type {
	case FieldTypeString, FieldTypeInteger, FieldTypeNumber, FieldTypeBoolean, FieldTypeDate, FieldTypeJSON:
		return nil
	default:
		return fmt.Errorf("field %q has unsupported type %q", f.Name, f.Type)
	}
}
