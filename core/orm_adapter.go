package core

import (
	"fmt"
	"strings"

	"github.com/momkencom/momken-framework/orm"
)

// ORMModel converts a core model declaration into database-neutral ORM
// metadata. The ORM package remains independent and never imports core.
func ORMModel(model ModelDefinition) (orm.Model, error) {
	if err := model.ValidateDefinition(); err != nil {
		return orm.Model{}, err
	}
	name := strings.TrimSpace(model.Name)
	table := strings.ToLower(strings.ReplaceAll(name, ".", "_"))
	result := orm.Model{Name: name, Table: table, Fields: make([]orm.Field, 0, len(model.Fields))}
	for _, field := range model.Fields {
		kind, err := ormFieldType(field.Type)
		if err != nil {
			return orm.Model{}, fmt.Errorf("model %q field %q: %w", name, field.Name, err)
		}
		result.Fields = append(result.Fields, orm.Field{
			Name:     field.Name,
			Column:   field.Name,
			Type:     kind,
			Nullable: !field.Required,
			Unique:   field.Unique,
		})
	}
	return result, nil
}

func ormFieldType(kind FieldType) (orm.FieldType, error) {
	switch kind {
	case FieldTypeString:
		return orm.FieldString, nil
	case FieldTypeInteger:
		return orm.FieldInteger, nil
	case FieldTypeNumber:
		return orm.FieldFloat, nil
	case FieldTypeBoolean:
		return orm.FieldBoolean, nil
	case FieldTypeDate:
		return orm.FieldDate, nil
	case FieldTypeJSON:
		return orm.FieldJSON, nil
	default:
		return "", fmt.Errorf("unsupported core field type %q", kind)
	}
}

// RegisterORMModels exports the current core registry snapshot to an ORM
// registry. Registration is deterministic and fails on the first conflict.
func RegisterORMModels(source *Registry, target *orm.Registry) error {
	if source == nil || target == nil {
		return fmt.Errorf("source and target registries are required")
	}
	for _, name := range source.ModelNames() {
		definition, ok := source.Model(name)
		if !ok {
			return fmt.Errorf("model %q disappeared during registry snapshot", name)
		}
		model, err := ORMModel(definition)
		if err != nil {
			return err
		}
		if err := target.Register(model); err != nil {
			return fmt.Errorf("register ORM model %q: %w", name, err)
		}
	}
	return nil
}
