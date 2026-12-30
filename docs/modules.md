# Module system

Modules are declared with a `ModuleManifest` containing a unique name, version, optional dependencies, and model definitions.

`ResolveModules` validates the manifest set and returns a deterministic dependency-first order. It rejects missing dependencies, self-dependencies, duplicate module names, and dependency cycles. The resolver is pure: it does not mutate a registry or perform I/O.

```go
ordered, err := core.ResolveModules([]core.ModuleManifest{
    {Name: "sales", Version: "0.1.0", Dependencies: []string{"contacts"}},
    {Name: "contacts", Version: "0.1.0"},
})
if err != nil {
    return err
}
for _, module := range ordered {
    // Register module models and services in this order.
}
```

The next core milestone will add module loading, registration rollback, service providers, and lifecycle integration.
