# Momken ORM

A standalone Go ORM foundation with database-neutral metadata, query building, connection lifecycle, transaction helpers, and schema inspection.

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

## Transactions

```go
err := orm.WithinTransaction(ctx, db, nil, func(tx *sql.Tx) error {
    _, err := tx.ExecContext(ctx, "UPDATE accounts SET balance = balance - ? WHERE id = ?", amount, accountID)
    return err
})
```

Use the placeholder syntax appropriate to the selected dialect. The helper commits on success and rolls back on callback failure; rollback errors are preserved with the original error.

## Model metadata and Core integration

The `orm` package does not depend on `core`. The optional adapter lives in `core` and converts core model declarations into ORM metadata:

```go
metadata, err := core.ORMModel(definition)
err = core.RegisterORMModels(coreRegistry, ormRegistry)
```

## Current scope

The package provides metadata registration, PostgreSQL/MySQL/SQLite dialect primitives, parameterized SELECT compilation, table/column inspection, managed `database/sql` pools, and transaction boundaries. CRUD execution, model scanning, relation loading, migrations, durable unit-of-work, and complete index/foreign-key inspection remain future work.
