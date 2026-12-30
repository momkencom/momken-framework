# Standalone ORM

The `orm` package is intentionally independent from `core`. It can be imported as:

```go
import "github.com/momkencom/momken-framework/orm"
```

## Architecture

- **Metadata registry:** stores model, field, and relation declarations.
- **Dialect:** quotes identifiers, formats placeholders, and maps logical field types to SQL types.
- **Inspector:** reads database catalogs and returns normalized `DatabaseInfo`, `TableInfo`, `ColumnInfo`, `IndexInfo`, and `ForeignKeyInfo` structures.

## Supported databases

PostgreSQL, MySQL, and SQLite dialect primitives are included. Schema inspection currently reads table and column metadata. Index and foreign-key inspection are reserved in the normalized schema contract and will be implemented in the next inspection increment.

## Django-inspired direction

The public API is designed to grow toward model declarations, managers, lazy QuerySets, field/relation metadata, migrations, and introspection. Django is an architectural reference, not a compatibility target. Database-specific behavior must remain behind dialect boundaries.
