# Momken ORM

A standalone Go ORM foundation with a database-neutral metadata, query-building, and schema inspection API.

## Supported dialects

- PostgreSQL
- MySQL
- SQLite

The package uses Go's standard `database/sql` interfaces. Applications choose and register their own database driver; this package does not import or bundle a driver.

## Connection and inspection

```go
db, err := sql.Open("driver-name", "connection-string")
if err != nil { return err }

inspector, err := orm.NewInspector(db, orm.PostgresDialect{})
if err != nil { return err }

tables, err := inspector.InspectTables(ctx, "public")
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

## Django-inspired query building

```go
query := orm.From(orm.PostgresDialect{}, "contacts").
    Select("id", "email").
    Where("active", "=", true).
    OrderBy("id", true).
    Limit(25)

sql, args, err := query.Compile()
```

QuerySet operations are immutable and compile values to bound parameters. Identifiers are quoted through the selected dialect.

## Current scope

The initial package provides model metadata registration, dialect primitives, a parameterized SELECT QuerySet builder, and table/column introspection. Index and foreign-key inspection, migrations, relation loading, transactions, CRUD execution, and model persistence are planned next; they are not represented as implemented yet.
