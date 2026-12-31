package orm

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

// DatabaseConfig describes a database/sql connection. Drivers are registered by
// the application; the ORM deliberately does not import vendor drivers.
type DatabaseConfig struct {
	Name            string
	Driver          string
	DSN             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

type DatabaseManager struct {
	mu  sync.RWMutex
	dbs map[string]*sql.DB
}

func NewDatabaseManager() *DatabaseManager {
	return &DatabaseManager{dbs: make(map[string]*sql.DB)}
}

// Add opens and validates a named connection. On failure, no connection is retained.
func (m *DatabaseManager) Add(ctx context.Context, cfg DatabaseConfig) error {
	if m == nil {
		return fmt.Errorf("database manager is nil")
	}
	cfg.Name = strings.TrimSpace(cfg.Name)
	cfg.Driver = strings.TrimSpace(cfg.Driver)
	if cfg.Name == "" || cfg.Driver == "" {
		return fmt.Errorf("database name and driver are required")
	}
	if cfg.DSN == "" {
		return fmt.Errorf("database %q DSN is required", cfg.Name)
	}
	if cfg.MaxOpenConns < 0 || cfg.MaxIdleConns < 0 || cfg.ConnMaxLifetime < 0 || cfg.ConnMaxIdleTime < 0 {
		return fmt.Errorf("database %q connection limits and durations cannot be negative", cfg.Name)
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.dbs[cfg.Name]; exists {
		return fmt.Errorf("database %q is already registered", cfg.Name)
	}
	db, err := sql.Open(cfg.Driver, cfg.DSN)
	if err != nil {
		return fmt.Errorf("open database %q: %w", cfg.Name, err)
	}
	if cfg.MaxOpenConns > 0 {
		db.SetMaxOpenConns(cfg.MaxOpenConns)
	}
	if cfg.MaxIdleConns > 0 {
		db.SetMaxIdleConns(cfg.MaxIdleConns)
	}
	if cfg.ConnMaxLifetime > 0 {
		db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	}
	if cfg.ConnMaxIdleTime > 0 {
		db.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return fmt.Errorf("ping database %q: %w", cfg.Name, err)
	}
	m.dbs[cfg.Name] = db
	return nil
}

func (m *DatabaseManager) Get(name string) (*sql.DB, bool) {
	if m == nil {
		return nil, false
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	db, ok := m.dbs[name]
	return db, ok
}

// Close closes all managed connections and returns every close error.
func (m *DatabaseManager) Close() error {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	dbs := m.dbs
	m.dbs = make(map[string]*sql.DB)
	m.mu.Unlock()

	var result error
	for name, db := range dbs {
		if err := db.Close(); err != nil {
			result = errors.Join(result, fmt.Errorf("close database %q: %w", name, err))
		}
	}
	return result
}
