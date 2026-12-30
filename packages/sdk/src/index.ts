export type FieldType =
  | "string"
  | "integer"
  | "number"
  | "boolean"
  | "date"
  | "json";

const FIELD_TYPES: readonly FieldType[] = [
  "string", "integer", "number", "boolean", "date", "json",
];

export interface FieldDefinition {
  name: string;
  type: FieldType;
  required?: boolean;
  readOnly?: boolean;
  unique?: boolean;
  description?: string;
}

export interface ModelDefinition {
  name: `${string}.${string}`;
  description?: string;
  fields: FieldDefinition[];
}

export type Lifecycle =
  | "before_create"
  | "after_create"
  | "before_update"
  | "after_update"
  | "before_delete"
  | "after_delete";

export interface ModuleManifest {
  name: string;
  version: string;
  description?: string;
  dependencies?: string[];
  models?: ModelDefinition[];
}

export function validateModelDefinition(model: ModelDefinition): string[] {
  const errors: string[] = [];
  if (!model.name.trim().includes(".")) {
    errors.push("Model name must use module.model form.");
  }
  if (model.fields.length === 0) {
    errors.push(`Model "${model.name}" must define at least one field.`);
  }
  const seen = new Set<string>();
  for (const field of model.fields) {
    if (!field.name.trim()) errors.push("Field name is required.");
    if (seen.has(field.name)) errors.push(`Duplicate field "${field.name}".`);
    seen.add(field.name);
    if (!FIELD_TYPES.includes(field.type)) {
      errors.push(`Field "${field.name}" has unsupported type "${field.type}".`);
    }
  }
  return errors;
}
