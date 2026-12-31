package orm

import (
	"context"
	"database/sql"
	"testing"
)

type persistenceExecutorStub struct{}

func (persistenceExecutorStub) ExecContext(context.Context, string, ...any) (sql.Result, error) {
	return nil, nil
}
func (persistenceExecutorStub) QueryContext(context.Context, string, ...any) (*sql.Rows, error) {
	return nil, nil
}
func (persistenceExecutorStub) QueryRowContext(context.Context, string, ...any) *sql.Row {
	return nil
}

func TestNewRepositoryRequiresPrimaryKey(t *testing.T) {
	model := Model{Name: "Contact", Table: "contacts", Fields: []Field{{Name: "email", Type: FieldString}}}
	if _, err := NewRepository(persistenceExecutorStub{}, SQLiteDialect{}, model, nil); err == nil {
		t.Fatal("expected missing primary key error")
	}
}

func TestNewRepositoryValidatesDependencies(t *testing.T) {
	model := Model{Name: "Contact", Table: "contacts", Fields: []Field{{Name: "id", Type: FieldInteger, PrimaryKey: true}}}
	if _, err := NewRepository(nil, SQLiteDialect{}, model, nil); err == nil {
		t.Fatal("expected missing executor error")
	}
	if _, err := NewRepository(persistenceExecutorStub{}, nil, model, nil); err == nil {
		t.Fatal("expected missing dialect error")
	}
	if _, err := NewRepository(persistenceExecutorStub{}, SQLiteDialect{}, Model{}, nil); err == nil {
		t.Fatal("expected invalid model error")
	}
}

func TestRepositoryCopiesModelMetadata(t *testing.T) {
	fields := []Field{{Name: "id", Type: FieldInteger, PrimaryKey: true}}
	model := Model{Name: "Contact", Table: "contacts", Fields: fields}
	repository, err := NewRepository(persistenceExecutorStub{}, SQLiteDialect{}, model, nil)
	if err != nil {
		t.Fatal(err)
	}
	fields[0].Name = "changed"
	model.Fields[0].Name = "also_changed"
	if repository.model.Fields[0].Name != "id" {
		t.Fatalf("repository metadata was not copied: %#v", repository.model.Fields)
	}
}

func TestUnitOfWorkRejectsInactiveOperations(t *testing.T) {
	var unit *UnitOfWork
	if _, err := unit.Repository(Model{}, nil); err == nil {
		t.Fatal("expected inactive repository error")
	}
	if err := unit.Commit(); err == nil {
		t.Fatal("expected inactive commit error")
	}
	if err := unit.Rollback(); err == nil {
		t.Fatal("expected inactive rollback error")
	}
}

func TestBeginUnitOfWorkValidatesInputs(t *testing.T) {
	if _, err := BeginUnitOfWork(context.Background(), nil, SQLiteDialect{}, nil); err == nil {
		t.Fatal("expected missing database error")
	}
	if _, err := BeginUnitOfWork(context.Background(), &sql.DB{}, nil, nil); err == nil {
		t.Fatal("expected missing dialect error")
	}
}
