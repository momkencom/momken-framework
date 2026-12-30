# Architecture

## Overview

Momken Framework starts as a modular monolith. A single application process owns a registry of module metadata and coordinates core services. Modules are isolated by package boundaries and explicit registration, not by network boundaries.

## Core boundaries

- **Model metadata:** declarative model and field definitions.
- **Registry:** application-scoped storage for registered model definitions.
- **Validation:** deterministic validation against metadata, independent of persistence.
- **Lifecycle hooks:** ordered extension points around future persistence operations.
- **TypeScript SDK:** language-level contracts for module manifests and metadata.

## Module lifecycle (target)

1. Discover module manifests.
2. Resolve and validate dependencies.
3. Register model metadata.
4. Register services and lifecycle hooks.
5. Freeze the registry before serving requests.

The current foundation implements model registration, dependency resolution, an application-scoped module manager, atomic model batch registration, and lifecycle hooks. Filesystem/package discovery, service containers, registry freezing, and hot reload remain planned follow-up work.

## Deliberate non-goals for core v0.1

Database adapters, ORM/query builder, HTTP server, authentication, workflow engine, UI rendering, and business-domain modules are outside this initial slice. Interfaces will be introduced when a concrete adapter is implemented rather than speculating about every future backend.
