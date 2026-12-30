package orm

import "testing"

func TestDialectPlaceholders(t *testing.T) {
	tests := []struct {
		name string
		d    Dialect
		want string
	}{
		{"postgres", PostgresDialect{}, "$3"},
		{"mysql", MySQLDialect{}, "?"},
		{"sqlite", SQLiteDialect{}, "?"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.d.Placeholder(3); got != tt.want {
				t.Fatalf("got %q want %q", got, tt.want)
			}
		})
	}
}

func TestDialectDataTypes(t *testing.T) {
	tests := []struct {
		name  string
		d     Dialect
		field Field
		want  string
	}{
		{"postgres json", PostgresDialect{}, Field{Type: FieldJSON}, "JSONB"},
		{"mysql auto", MySQLDialect{}, Field{Type: FieldAuto}, "BIGINT AUTO_INCREMENT"},
		{"sqlite boolean", SQLiteDialect{}, Field{Type: FieldBoolean}, "INTEGER"},
		{"postgres string", PostgresDialect{}, Field{Type: FieldString, Size: 80}, "VARCHAR(80)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.d.DataType(tt.field)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("got %q want %q", got, tt.want)
			}
		})
	}
}

func TestRegistryRegisterAndDefensiveCopy(t *testing.T) {
	r := NewRegistry()
	m := Model{Name: "contacts.Contact", Table: "contacts", Fields: []Field{{Name: "id", Type: FieldAuto, PrimaryKey: true}}}
	if err := r.Register(m); err != nil {
		t.Fatal(err)
	}
	m.Fields[0].Name = "changed"
	got, ok := r.Get("contacts.Contact")
	if !ok {
		t.Fatal("model missing")
	}
	if got.Fields[0].Name != "id" {
		t.Fatalf("registry was mutated: %q", got.Fields[0].Name)
	}
}

func TestRegistryRejectsDuplicateColumn(t *testing.T) {
	r := NewRegistry()
	err := r.Register(Model{Name: "x", Table: "x", Fields: []Field{
		{Name: "a", Column: "same", Type: FieldString},
		{Name: "b", Column: "same", Type: FieldString},
	}})
	if err == nil {
		t.Fatal("expected duplicate column error")
	}
}

func TestQuoteIdentifierEscapes(t *testing.T) {
	if got := (PostgresDialect{}).QuoteIdentifier(`a"b`); got != `"a""b"` {
		t.Fatalf("unexpected quote: %s", got)
	}
	if got := (MySQLDialect{}).QuoteIdentifier("a`b"); got != "`a``b`" {
		t.Fatalf("unexpected quote: %s", got)
	}
}
