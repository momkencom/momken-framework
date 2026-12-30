package core

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
)

type Config struct {
	mu     sync.RWMutex
	values map[string]string
}

func NewConfig(values map[string]string) *Config {
	c := &Config{values: make(map[string]string, len(values))}
	for key, value := range values {
		c.values[strings.ToLower(key)] = value
	}
	return c
}

func ConfigFromEnv(prefix string) *Config {
	values := make(map[string]string)
	for _, item := range os.Environ() {
		key, value, ok := strings.Cut(item, "=")
		if !ok || (prefix != "" && !strings.HasPrefix(key, prefix)) {
			continue
		}
		key = strings.TrimPrefix(key, prefix)
		key = strings.TrimLeft(key, "_")
		values[strings.ToLower(strings.ReplaceAll(key, "_", "."))] = value
	}
	return NewConfig(values)
}

func (c *Config) Set(key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.values[strings.ToLower(key)] = value
}

func (c *Config) String(key string, fallback ...string) string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if value, ok := c.values[strings.ToLower(key)]; ok {
		return value
	}
	if len(fallback) > 0 {
		return fallback[0]
	}
	return ""
}

func (c *Config) Bool(key string, fallback bool) (bool, error) {
	value := c.String(key)
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("config %q: %w", key, err)
	}
	return parsed, nil
}

func (c *Config) Int(key string, fallback int) (int, error) {
	value := c.String(key)
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("config %q: %w", key, err)
	}
	return parsed, nil
}

func (c *Config) Snapshot() map[string]string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make(map[string]string, len(c.values))
	for key, value := range c.values {
		result[key] = value
	}
	return result
}
