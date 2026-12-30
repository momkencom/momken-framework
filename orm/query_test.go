package orm

import (
	"reflect"
	"testing"
)

func TestQuerySetCompilePostgres(t *testing.T) {
	query := From(PostgresDialect{}, "contacts").
		Select("id", "email").
		Where("active", "=", true).
		Where("email", "LIKE", "%@example.com").
		OrderBy("id", true).
		Limit(20).
		Offset(40)

	sql, args, err := query.Compile()
	if err != nil {
		t.Fatal(err)
	}
	wantSQL := `SELECT "id", "email" FROM "contacts" WHERE "active" = $1 AND "email" LIKE $2 ORDER BY "id" DESC LIMIT 20 OFFSET 40`
	if sql != wantSQL {
		t.Fatalf("SQL mismatch:\n got: %s\nwant: %s", sql, wantSQL)
	}
	if !reflect.DeepEqual(args, []any{true, "%@example.com"}) {
		t.Fatalf("unexpected args: %#v", args)
	}
}

func TestQuerySetCompileSQLite(t *testing.T) {
	sql, args, err := From(SQLiteDialect{}, "users").Where("id", "=", 7).Compile()
	if err != nil {
		t.Fatal(err)
	}
	if sql != `SELECT * FROM "users" WHERE "id" = ?` {
		t.Fatalf("unexpected SQL: %s", sql)
	}
	if !reflect.DeepEqual(args, []any{7}) {
		t.Fatalf("unexpected args: %#v", args)
	}
}

func TestQuerySetRejectsUnsafeOperator(t *testing.T) {
	_, _, err := From(PostgresDialect{}, "users").Where("id", "DROP TABLE", 1).Compile()
	if err == nil {
		t.Fatal("expected unsupported operator error")
	}
}

func TestQuerySetDoesNotMutatePreviousValue(t *testing.T) {
	base := From(PostgresDialect{}, "users")
	filtered := base.Where("active", "=", true)
	baseSQL, _, err := base.Compile()
	if err != nil {
		t.Fatal(err)
	}
	filteredSQL, _, err := filtered.Compile()
	if err != nil {
		t.Fatal(err)
	}
	if baseSQL != `SELECT * FROM "users"` {
		t.Fatalf("base query mutated: %s", baseSQL)
	}
	if filteredSQL == baseSQL {
		t.Fatal("expected derived query to include filter")
	}
}
