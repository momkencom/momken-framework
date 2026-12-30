# Momken Framework

A modular enterprise application framework with a Go core engine and a TypeScript SDK.

> **Status:** early foundation (v0.x). APIs are experimental and may change.

## Goals

- Build enterprise applications from independently versioned modules.
- Define models and fields as metadata rather than hand-writing repetitive CRUD.
- Keep the core framework independent from transport, database, and UI choices.
- Provide deterministic validation and lifecycle hooks.
- Expose a TypeScript SDK for module authors and application integrations.

## Repository layout

- `core/` — Go model metadata, module loading, dependency injection, configuration, service providers, and application lifecycle.
- `orm/` — standalone Go ORM foundation, dialect primitives, QuerySet SQL builder, and schema inspection.
- `packages/sdk/` — TypeScript SDK contracts.
- `docs/` — architecture and extension guidance.
- `.github/workflows/` — continuous integration.

## Requirements

- Go 1.23+
- Node.js 22+
- npm 10+

## Quick start

```bash
go test -race ./...
go vet ./...
cd packages/sdk && npm install && npm test
```

## Go example

```go
package main

import (
    "fmt"
    "github.com/momkencom/momken-framework/core"
)

func main() {
    registry := core.NewRegistry()
    err := registry.Register(core.ModelDefinition{
        Name: "contacts.contact",
        Fields: []core.FieldDefinition{
            {Name: "name", Type: core.FieldTypeString, Required: true},
            {Name: "email", Type: core.FieldTypeString},
        },
    })
    if err != nil { panic(err) }
    fmt.Println(registry.ModelNames())
}
```

## Design principles

1. Explicit metadata and predictable behavior.
2. Modular monolith first; service extraction only when justified.
3. Interfaces at infrastructure boundaries.
4. No implicit global state.
5. Compatibility and migration paths are part of the public API.

## Scope

The core foundation and initial standalone ORM package are under active development. Authentication, workflows, UI, ERP modules, and marketplace features remain out of scope for the current foundation.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) and [docs/architecture.md](docs/architecture.md).

## License

Apache-2.0. See [LICENSE](LICENSE).
