# Module authoring (initial contract)

A module owns a namespace and declares its models through `ModelDefinition`. Model names use `module.model` form (for example, `contacts.contact`). Field names must be unique within a model and field types must be one of the supported core types.

The current Go API registers model metadata explicitly:

```go
registry := core.NewRegistry()
err := registry.Register(core.ModelDefinition{
    Name: "contacts.contact",
    Fields: []core.FieldDefinition{
        {Name: "name", Type: core.FieldTypeString, Required: true},
    },
})
```

Use `Validate(model, values)` before persistence. Lifecycle hooks are registered with `HookRegistry`; hooks run in registration order and stop at the first error.
