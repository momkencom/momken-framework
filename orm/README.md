# Momken ORM

A standalone Go ORM foundation with a stable, database-neutral metadata and schema inspection API.

## Supported dialects

- PostgreSQL
- MySQL
- SQLite

The package uses Go's standard `database/sql` interfaces. Applications choose and register their own database driver; this package does not import or bundle a driver.

## Quick start

```go
package main

import (
    "database/sql"
    "log"

    "github.com/momkencom/momken-framework/orm"
    _ "your/selected/sql-driver"
)

func main() {
    db, err := sql.Open("driver-name", "connection-string")
    if err != nil { log.Fatal(err) }

    inspector, err := orm.NewInspector(db, orm.PostgresDialect{})
    if err != nil { log.Fatal(err) }
    _ = inspector
}
```

## Model metadata

```go
registry := orm.NewRegistry()
err := registry.Register(orm.Model{
    Name: "contacts.Contact",
    Table: "contacts",
    Fields: []orm.Field{
        {Name: "id", Type: orm.FieldAuto, PrimaryKey: true},
        {Name: "name", Type: orm.FieldString, Size: 160},
        {Name: "email", Type: orm.FieldString, Unique: true},
    },
})
```

## Schema inspection

```go
tables, err := inspector.InspectTables(ctx, "public")
```

The inspector normalizes table and column metadata into the same structures regardless of the selected database dialect. Dialect-specific details remain available in `DatabaseType`.

## Current scope

This first foundation release provides model metadata registration, dialect primitives, and database schema inspection. QuerySet/Manager CRUD, migrations, relation loading, transactions, and model persistence are planned as subsequent layers; they are not represented as implemented yet.
