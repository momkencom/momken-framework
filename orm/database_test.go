package orm

import (
	"context"
	"database/sql"
	"testing"
)

func TestDatabaseManagerRejectsInvalidConfig(t *testing.T) {
	manager := NewDatabaseManager()
	tests := []struct {
		name   string
		config DatabaseConfig
	}{
		{"missing name", DatabaseConfig{Driver: "driver", DSN: "dsn"}},
		{"missing driver", DatabaseConfig{Name: "default", DSN: "dsn"}},
		{"missing dsn", DatabaseConfig{Name: "default", Driver: "driver"}},
		{"negative pool", DatabaseConfig{Name: "default", Driver: "driver", DSN: "dsn", MaxOpenConns: -1}},
		{"negative lifetime", DatabaseConfig{Name: "default", Driver: "driver", DSN: "dsn", ConnMaxLifetime: -1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := manager.Add(context.Background(), tt.config); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
	if _, ok := manager.Get("default"); ok {
		t.Fatal("invalid config registered a connection")
	}
}

func TestDatabaseManagerCloseEmpty(t *testing.T) {
	if err := NewDatabaseManager().Close(); err != nil {
		t.Fatal(err)
	}
}

func TestWithinTransactionValidatesInputs(t *testing.T) {
	if err := WithinTransaction(context.Background(), nil, nil, func(*sql.Tx) error { return nil }); err == nil {
		t.Fatal("expected nil database error")
	}
	if err := WithinTransaction(context.Background(), nil, nil, nil); err == nil {
		t.Fatal("expected nil database error")
	}
}
