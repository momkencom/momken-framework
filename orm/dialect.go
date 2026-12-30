package orm

import (
	"fmt"
	"strings"
)

type Dialect interface {
	Name() string
	QuoteIdentifier(string) string
	Placeholder(int) string
	DataType(Field) (string, error)
}

type PostgresDialect struct{}
type MySQLDialect struct{}
type SQLiteDialect struct{}

func (PostgresDialect) Name() string { return "postgres" }
func (MySQLDialect) Name() string    { return "mysql" }
func (SQLiteDialect) Name() string   { return "sqlite" }

func (PostgresDialect) QuoteIdentifier(s string) string {
	return "\"" + strings.ReplaceAll(s, "\"", "\"\"") + "\""
}
func (MySQLDialect) QuoteIdentifier(s string) string {
	return "`" + strings.ReplaceAll(s, "`", "``") + "`"
}
func (SQLiteDialect) QuoteIdentifier(s string) string {
	return "\"" + strings.ReplaceAll(s, "\"", "\"\"") + "\""
}
func (PostgresDialect) Placeholder(n int) string { return fmt.Sprintf("$%d", n) }
func (MySQLDialect) Placeholder(int) string      { return "?" }
func (SQLiteDialect) Placeholder(int) string     { return "?" }

func sqlType(dialect string, f Field) (string, error) {
	switch f.Type {
	case FieldAuto:
		switch dialect {
		case "postgres":
			return "BIGSERIAL", nil
		case "mysql":
			return "BIGINT AUTO_INCREMENT", nil
		case "sqlite":
			return "INTEGER", nil
		}
	case FieldString:
		n := f.Size
		if n <= 0 {
			n = 255
		}
		return fmt.Sprintf("VARCHAR(%d)", n), nil
	case FieldText:
		return "TEXT", nil
	case FieldInteger:
		return "INTEGER", nil
	case FieldBigInteger:
		return "BIGINT", nil
	case FieldBoolean:
		if dialect == "sqlite" {
			return "INTEGER", nil
		}
		return "BOOLEAN", nil
	case FieldFloat:
		return "DOUBLE PRECISION", nil
	case FieldDecimal:
		p, s := f.Precision, f.Scale
		if p <= 0 {
			p = 18
		}
		if s < 0 {
			s = 0
		}
		return fmt.Sprintf("DECIMAL(%d,%d)", p, s), nil
	case FieldDate:
		return "DATE", nil
	case FieldDateTime:
		if dialect == "sqlite" {
			return "DATETIME", nil
		}
		return "TIMESTAMP", nil
	case FieldJSON:
		if dialect == "postgres" {
			return "JSONB", nil
		}
		return "JSON", nil
	case FieldUUID:
		if dialect == "postgres" {
			return "UUID", nil
		}
		return "CHAR(36)", nil
	case FieldBinary:
		if dialect == "mysql" {
			return "LONGBLOB", nil
		}
		return "BLOB", nil
	}
	return "", fmt.Errorf("unsupported field type %q for %s", f.Type, dialect)
}

func (PostgresDialect) DataType(f Field) (string, error) { return sqlType("postgres", f) }
func (MySQLDialect) DataType(f Field) (string, error)    { return sqlType("mysql", f) }
func (SQLiteDialect) DataType(f Field) (string, error)   { return sqlType("sqlite", f) }
