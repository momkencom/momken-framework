# Module runtime

The core module runtime consists of `ModuleManager`, `ModuleManifest`, and the model `Registry`.

## Loading modules

`ModuleManager.Load` accepts a batch of manifests. It validates module metadata, resolves dependencies, checks model namespaces, and registers the batch's models atomically. Dependencies may be included in the same batch or loaded in an earlier call.

A module may only register models under its own namespace: module `contacts` may register `contacts.contact`, but not `sales.order`.

## Atomicity

The registry validates the entire model batch and checks all name conflicts before mutating its internal map. A failed module load does not mark any module as loaded and does not leave partially registered models behind.

Concurrent calls to `Load` are serialized per manager. The registry itself is safe for concurrent reads and writes. Module loading is serialized per manager so only one concurrent request can successfully register a given module name.

## Snapshots

`LoadedModules` returns a stable name-sorted snapshot. Returned manifests and model field slices are defensive copies; callers cannot mutate manager or registry state through returned values.

## Example

```go
registry := core.NewRegistry()
modules := core.NewModuleManager(registry)

_, err := modules.Load([]core.ModuleManifest{
    {
        Name: "contacts",
        Version: "1.0.0",
        Models: []core.ModelDefinition{
            {
                Name: "contacts.contact",
                Fields: []core.FieldDefinition{
                    {Name: "name", Type: core.FieldTypeString, Required: true},
                },
            },
        },
    },
})
if err != nil {
    return err
}
```
