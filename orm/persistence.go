package orm

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Executor is implemented by *sql.DB and *sql.Tx.
type Executor interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// LifecycleHooks lets a persistence payload validate or react to writes.
// Hooks receive a defensive copy; mutating it does not alter the caller's map.
type LifecycleHooks interface {
	BeforeSave(context.Context, Model, map[string]any) error
	AfterSave(context.Context, Model, map[string]any) error
	BeforeDelete(context.Context, Model, map[string]any) error
	AfterDelete(context.Context, Model, map[string]any) error
}

// Repository executes CRUD operations for one registered model.
type Repository struct {
	executor Executor
	dialect  Dialect
	model    Model
	hooks    LifecycleHooks
}

func NewRepository(executor Executor, dialect Dialect, model Model, hooks LifecycleHooks) (*Repository, error) {
	if executor == nil {
		return nil, fmt.Errorf("persistence executor is required")
	}
	if dialect == nil {
		return nil, fmt.Errorf("persistence dialect is required")
	}
	if strings.TrimSpace(model.Table) == "" || len(model.Fields) == 0 {
		return nil, fmt.Errorf("persistence model requires a table and fields")
	}
	if _, err := primaryKey(model); err != nil {
		return nil, err
	}
	return &Repository{executor: executor, dialect: dialect, model: cloneORMModel(model), hooks: hooks}, nil
}

func cloneORMModel(model Model) Model {
	model.Fields = append([]Field(nil), model.Fields...)
	model.Relations = append([]Relation(nil), model.Relations...)
	return model
}

func primaryKey(model Model) (Field, error) {
	var found *Field
	for i := range model.Fields {
		if model.Fields[i].PrimaryKey {
			if found != nil {
				return Field{}, fmt.Errorf("model %q has multiple primary keys", model.Name)
			}
			field := model.Fields[i]
			found = &field
		}
	}
	if found == nil {
		return Field{}, fmt.Errorf("model %q requires a primary key for CRUD operations", model.Name)
	}
	return *found, nil
}

func fieldColumn(field Field) string {
	if strings.TrimSpace(field.Column) != "" {
		return field.Column
	}
	return field.Name
}

func (r *Repository) knownFields(values map[string]any, allowPrimaryAuto bool) ([]Field, []any, error) {
	fields := make([]Field, 0, len(values))
	consumed := make(map[string]struct{}, len(values))
	for _, field := range r.model.Fields {
		value, key, ok := lookupFieldValue(values, field)
		if !ok {
			continue
		}
		consumed[key] = struct{}{}
		if allowPrimaryAuto && field.PrimaryKey && field.AutoIncrement && value == nil {
			continue
		}
		fields = append(fields, field)
	}
	for key := range values {
		if _, ok := consumed[key]; !ok {
			return nil, nil, fmt.Errorf("model %q has no field %q", r.model.Name, key)
		}
	}
	sort.Slice(fields, func(i, j int) bool { return fieldColumn(fields[i]) < fieldColumn(fields[j]) })
	args := make([]any, 0, len(fields))
	for _, field := range fields {
		value, _, _ := lookupFieldValue(values, field)
		args = append(args, value)
	}
	return fields, args, nil
}

func lookupFieldValue(values map[string]any, field Field) (any, string, bool) {
	if value, ok := values[field.Name]; ok {
		return value, field.Name, true
	}
	column := fieldColumn(field)
	if value, ok := values[column]; ok {
		return value, column, true
	}
	return nil, "", false
}

func (r *Repository) Create(ctx context.Context, values map[string]any) (sql.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(values) == 0 {
		return nil, fmt.Errorf("create values are required")
	}
	payload := cloneValues(values)
	if r.hooks != nil {
		if err := r.hooks.BeforeSave(ctx, cloneORMModel(r.model), cloneValues(payload)); err != nil {
			return nil, fmt.Errorf("before save: %w", err)
		}
	}
	fields, args, err := r.knownFields(payload, true)
	if err != nil {
		return nil, err
	}
	columns := make([]string, len(fields))
	marks := make([]string, len(fields))
	for i, field := range fields {
		columns[i] = r.dialect.QuoteIdentifier(fieldColumn(field))
		marks[i] = r.dialect.Placeholder(i + 1)
	}
	query := "INSERT INTO " + r.dialect.QuoteIdentifier(r.model.Table)
	if len(fields) == 0 {
		query += " DEFAULT VALUES"
	} else {
		query += " (" + strings.Join(columns, ", ") + ") VALUES (" + strings.Join(marks, ", ") + ")"
	}
	result, err := r.executor.ExecContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("create %s: %w", r.model.Name, err)
	}
	if r.hooks != nil {
		if err := r.hooks.AfterSave(ctx, cloneORMModel(r.model), cloneValues(payload)); err != nil {
			return result, fmt.Errorf("after save: %w", err)
		}
	}
	return result, nil
}

func (r *Repository) Get(ctx context.Context, id any) (map[string]any, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	pk, err := primaryKey(r.model)
	if err != nil {
		return nil, err
	}
	columns := make([]string, len(r.model.Fields))
	for i, field := range r.model.Fields {
		columns[i] = r.dialect.QuoteIdentifier(fieldColumn(field))
	}
	query := "SELECT " + strings.Join(columns, ", ") + " FROM " + r.dialect.QuoteIdentifier(r.model.Table) +
		" WHERE " + r.dialect.QuoteIdentifier(fieldColumn(pk)) + " = " + r.dialect.Placeholder(1)
	rows, err := r.executor.QueryContext(ctx, query, id)
	if err != nil {
		return nil, fmt.Errorf("get %s: %w", r.model.Name, err)
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, sql.ErrNoRows
	}
	values, err := scanRow(rows)
	if err != nil {
		return nil, err
	}
	if rows.Next() {
		return nil, fmt.Errorf("model %q primary key returned multiple rows", r.model.Name)
	}
	return values, rows.Err()
}

func (r *Repository) Update(ctx context.Context, id any, values map[string]any) (sql.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(values) == 0 {
		return nil, fmt.Errorf("update values are required")
	}
	pk, err := primaryKey(r.model)
	if err != nil {
		return nil, err
	}
	payload := cloneValues(values)
	if r.hooks != nil {
		if err := r.hooks.BeforeSave(ctx, cloneORMModel(r.model), cloneValues(payload)); err != nil {
			return nil, fmt.Errorf("before save: %w", err)
		}
	}
	fields, args, err := r.knownFields(payload, false)
	if err != nil {
		return nil, err
	}
	sets := make([]string, len(fields))
	for i, field := range fields {
		if field.PrimaryKey {
			return nil, fmt.Errorf("primary key field %q cannot be updated", field.Name)
		}
		sets[i] = r.dialect.QuoteIdentifier(fieldColumn(field)) + " = " + r.dialect.Placeholder(i+1)
	}
	args = append(args, id)
	query := "UPDATE " + r.dialect.QuoteIdentifier(r.model.Table) + " SET " + strings.Join(sets, ", ") +
		" WHERE " + r.dialect.QuoteIdentifier(fieldColumn(pk)) + " = " + r.dialect.Placeholder(len(args))
	result, err := r.executor.ExecContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("update %s: %w", r.model.Name, err)
	}
	if r.hooks != nil {
		if err := r.hooks.AfterSave(ctx, cloneORMModel(r.model), cloneValues(payload)); err != nil {
			return result, fmt.Errorf("after save: %w", err)
		}
	}
	return result, nil
}

func (r *Repository) Delete(ctx context.Context, id any) (sql.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	pk, err := primaryKey(r.model)
	if err != nil {
		return nil, err
	}
	payload := map[string]any{pk.Name: id}
	if r.hooks != nil {
		if err := r.hooks.BeforeDelete(ctx, cloneORMModel(r.model), cloneValues(payload)); err != nil {
			return nil, fmt.Errorf("before delete: %w", err)
		}
	}
	query := "DELETE FROM " + r.dialect.QuoteIdentifier(r.model.Table) + " WHERE " +
		r.dialect.QuoteIdentifier(fieldColumn(pk)) + " = " + r.dialect.Placeholder(1)
	result, err := r.executor.ExecContext(ctx, query, id)
	if err != nil {
		return nil, fmt.Errorf("delete %s: %w", r.model.Name, err)
	}
	if r.hooks != nil {
		if err := r.hooks.AfterDelete(ctx, cloneORMModel(r.model), cloneValues(payload)); err != nil {
			return result, fmt.Errorf("after delete: %w", err)
		}
	}
	return result, nil
}

func cloneValues(values map[string]any) map[string]any {
	copy := make(map[string]any, len(values))
	for key, value := range values {
		copy[key] = value
	}
	return copy
}

func scanRow(rows *sql.Rows) (map[string]any, error) {
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	raw := make([]any, len(columns))
	dest := make([]any, len(columns))
	for i := range raw {
		dest[i] = &raw[i]
	}
	if err := rows.Scan(dest...); err != nil {
		return nil, err
	}
	result := make(map[string]any, len(columns))
	for i, column := range columns {
		if data, ok := raw[i].([]byte); ok {
			result[column] = append([]byte(nil), data...)
		} else {
			result[column] = raw[i]
		}
	}
	return result, nil
}

// UnitOfWork owns one SQL transaction and prevents use after completion.
type UnitOfWork struct {
	tx      *sql.Tx
	dialect Dialect
	state   unitOfWorkState
}

type unitOfWorkState uint8

const (
	unitOfWorkActive unitOfWorkState = iota
	unitOfWorkCommitted
	unitOfWorkRolledBack
)

func BeginUnitOfWork(ctx context.Context, db *sql.DB, dialect Dialect, opts *sql.TxOptions) (*UnitOfWork, error) {
	if db == nil {
		return nil, fmt.Errorf("unit of work database is required")
	}
	if dialect == nil {
		return nil, fmt.Errorf("unit of work dialect is required")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	tx, err := db.BeginTx(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("begin unit of work: %w", err)
	}
	return &UnitOfWork{tx: tx, dialect: dialect}, nil
}

func (u *UnitOfWork) Repository(model Model, hooks LifecycleHooks) (*Repository, error) {
	if u == nil || u.state != unitOfWorkActive || u.tx == nil {
		return nil, errors.New("unit of work is not active")
	}
	return NewRepository(u.tx, u.dialect, model, hooks)
}

func (u *UnitOfWork) Commit() error {
	if u == nil || u.state != unitOfWorkActive || u.tx == nil {
		return errors.New("unit of work is not active")
	}
	if err := u.tx.Commit(); err != nil {
		u.state = unitOfWorkRolledBack
		return fmt.Errorf("commit unit of work: %w", err)
	}
	u.state = unitOfWorkCommitted
	return nil
}

func (u *UnitOfWork) Rollback() error {
	if u == nil || u.state != unitOfWorkActive || u.tx == nil {
		return errors.New("unit of work is not active")
	}
	err := u.tx.Rollback()
	u.state = unitOfWorkRolledBack
	if err != nil && !errors.Is(err, sql.ErrTxDone) {
		return fmt.Errorf("rollback unit of work: %w", err)
	}
	return nil
}
