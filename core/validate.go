package core

import (
	"fmt"
	"reflect"
)

// Validate checks a record map against a model's field metadata.
func Validate(model ModelDefinition, values map[string]any) error {
	if err := model.ValidateDefinition(); err != nil {
		return err
	}

	fields := make(map[string]FieldDefinition, len(model.Fields))
	for _, field := range model.Fields {
		fields[field.Name] = field
	}

	for name, value := range values {
		field, ok := fields[name]
		if !ok {
			return fmt.Errorf("model %q does not define field %q", model.Name, name)
		}
		if value == nil {
			if field.Required {
				return fmt.Errorf("field %q is required", name)
			}
			continue
		}
		if !matchesType(field.Type, value) {
			return fmt.Errorf("field %q expects %s, got %T", name, field.Type, value)
		}
	}

	for _, field := range model.Fields {
		if field.Required {
			value, exists := values[field.Name]
			if !exists || value == nil || (field.Type == FieldTypeString && value == "") {
				return fmt.Errorf("field %q is required", field.Name)
			}
		}
	}
	return nil
}

func matchesType(kind FieldType, value any) bool {
	switch kind {
	case FieldTypeString:
		_, ok := value.(string)
		return ok
	case FieldTypeInteger:
		switch value.(type) {
		case int, int8, int16, int32, int64:
			return true
		}
	case FieldTypeNumber:
		switch value.(type) {
		case int, int8, int16, int32, int64, float32, float64:
			return true
		}
	case FieldTypeBoolean:
		_, ok := value.(bool)
		return ok
	case FieldTypeDate:
		_, ok := value.(string)
		return ok
	case FieldTypeJSON:
		kind := reflect.TypeOf(value).Kind()
		return kind == reflect.Map || kind == reflect.Slice
	}
	return false
}
