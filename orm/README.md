# Momken ORM

A standalone Go ORM foundation with database-neutral metadata, query building, CRUD repositories, transaction-scoped units of work, connection lifecycle, and schema inspection.

## Database drivers

The package uses Go's standard `database/sql` interfaces and deliberately does not bundle vendor drivers. Applications register a driver (for example, a PostgreSQL, MySQL, or SQLite driver) and pass its registered name to `DatabaseManager`.

```go
manager := orm.NewDatabaseManager()
err := manager.Add(ctx, orm.DatabaseConfig{
    Name: "default", Driver: "registered-driver-name", DSN: connectionString,
    MaxOpenConns: 20, MaxIdleConns: 5,
})
if err != nil { return err }
defer manager.Close()
db, ok := manager.Get("default")
```

## Repositories and CRUD

A repository is bound to one model, executor, and SQL dialect. Model metadata must declare exactly one primary key for CRUD operations.

```go
repository, err := orm.NewRepository(db, orm.SQLiteDialect{}, model, hooks)
if err != nil { return err }

result, err := repository.Create(ctx, map[string]any{"email": "user@example.com"})
record, err := repository.Get(ctx, 42)
_, err = repository.Update(ctx, 42, map[string]any{"email": "new@example.com"})
_, err = repository.Delete(ctx, 42)
```

Values are bound parameters; identifiers are quoted by the dialect. Unknown fields and primary-key updates are rejected. Reads return a `map[string]any` keyed by database column names; binary values are copied out of driver buffers. The caller supplies the primary-key value for reads, updates, and deletes. Generated-key retrieval is intentionally left to the returned `sql.Result` and the selected driver's capabilities.

## Unit of Work

`BeginUnitOfWork` opens a SQL transaction. Repositories created from it share that transaction; call `Commit` or `Rollback` exactly once.

```go
uow, err := orm.BeginUnitOfWork(ctx, db, orm.PostgresDialect{}, nil)
if err != nil { return err }
contacts, err := uow.Repository(contactModel, nil)
if err != nil { _ = uow.Rollback(); return err }
if _, err = contacts.Create(ctx, map[string]any{"email": "user@example.com"}); err != nil {
    _ = uow.Rollback()
    return err
}
return uow.Commit()
```

A unit of work is a transaction boundary, not a deferred change tracker or identity map. It is intended to be used by one goroutine at a time. Once committed or rolled back, it rejects further repository creation or completion calls.

## Lifecycle hooks

Implement `LifecycleHooks` to run `BeforeSave`, `AfterSave`, `BeforeDelete`, and `AfterDelete`. Hooks receive defensive copies of model metadata and payload maps. Use a unit of work when hook failures must cause the surrounding transaction to be rolled back; an after-hook error occurs after the SQL statement has executed.

## Transactions

The lower-level `WithinTransaction` helper commits on success and rolls back on callback failure. Rollback errors are preserved with the original error. Use the placeholder syntax appropriate to the selected dialect when issuing raw SQL.

## Model metadata and Core integration

The `orm` package does not depend on `core`. The optional adapter lives in `core` and converts core model declarations into ORM metadata:

```go
metadata, err := core.ORMModel(definition)
err = core.RegisterORMModels(coreRegistry, ormRegistry)
```

## Current scope and limitations

The package provides metadata registration, PostgreSQL/MySQL/SQLite dialect primitives, parameterized SELECT compilation, CRUD repository operations, basic row scanning, transaction-scoped units of work, managed `database/sql` pools, and table/column inspection. It does not bundle SQL drivers, generate migrations, load relations, maintain an identity map, or provide a durable/distributed unit of work. Index and foreign-key inspection is not yet complete.
