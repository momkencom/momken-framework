# Standalone ORM

The `orm` package is intentionally independent from `core`. It can be imported as:

```go
import "github.com/momkencom/momken-framework/orm"
```

## Architecture

- **Metadata registry:** stores model, field, and relation declarations.
- **Dialect:** quotes identifiers, formats placeholders, and maps logical field types to SQL types.
- **QuerySet:** provides immutable SELECT query composition and parameterized SQL compilation.
- **Inspector:** reads database catalogs and returns normalized `DatabaseInfo`, `TableInfo`, and `ColumnInfo` structures.

## Supported databases

PostgreSQL, MySQL, and SQLite dialect primitives are included. Schema inspection currently reads table and column metadata. Index and foreign-key inspection are reserved in the normalized schema contract and will be implemented in the next inspection increment.

## Query building

The current QuerySet supports selected columns, equality/comparison/LIKE/IN/IS conditions, ordering, limit, and offset. Values are bound parameters; identifiers are dialect-quoted. It compiles SQL but does not execute queries or scan model instances yet.

## Django-inspired direction

Django is an architectural reference, not a compatibility target. The planned API layers are model instance persistence, managers and lazy QuerySets, relationship loading, migrations, and full schema introspection. Database-specific behavior must remain behind dialect boundaries.
