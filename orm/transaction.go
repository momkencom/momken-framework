package orm

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Beginner is implemented by *sql.DB and enables transaction helpers to be
// tested or embedded without coupling callers to a concrete connection pool.
type Beginner interface {
	BeginTx(context.Context, *sql.TxOptions) (*sql.Tx, error)
}

// WithinTransaction commits when fn succeeds and rolls back when it fails.
// A rollback failure is joined with the original callback error.
func WithinTransaction(ctx context.Context, db Beginner, opts *sql.TxOptions, fn func(*sql.Tx) error) error {
	if db == nil {
		return fmt.Errorf("transaction database is required")
	}
	if fn == nil {
		return fmt.Errorf("transaction callback is required")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	tx, err := db.BeginTx(ctx, opts)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	if err = fn(tx); err != nil {
		if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			return errors.Join(fmt.Errorf("transaction callback: %w", err), fmt.Errorf("rollback transaction: %w", rollbackErr))
		}
		return fmt.Errorf("transaction callback: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}
