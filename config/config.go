package config

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Config is a thread-safe key/value configuration store.
type Config struct {
	mu   sync.RWMutex
	data map[string]interface{}
}

// New creates an empty Config.
func New() *Config {
	return &Config{
		data: make(map[string]interface{}),
	}
}

// Get returns the raw value for key, or nil if missing.
func (c *Config) Get(key string) interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.data[key]
}

// Set stores value under key.
func (c *Config) Set(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = value
}

// Has reports whether key exists (even if value is empty string / nil).
func (c *Config) Has(key string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	_, ok := c.data[key]
	return ok
}

// GetString returns key as a string, or def when missing / empty.
func (c *Config) GetString(key, def string) string {
	v := c.Get(key)
	if v == nil {
		return def
	}
	s := fmt.Sprint(v)
	if s == "" {
		return def
	}
	return s
}

// GetInt returns key as an int, or def when missing / unparsable.
func (c *Config) GetInt(key string, def int) int {
	v := c.Get(key)
	if v == nil {
		return def
	}
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	case string:
		parsed, err := strconv.Atoi(strings.TrimSpace(n))
		if err != nil {
			return def
		}
		return parsed
	default:
		parsed, err := strconv.Atoi(strings.TrimSpace(fmt.Sprint(v)))
		if err != nil {
			return def
		}
		return parsed
	}
}

// GetBool returns key as a bool, or def when missing / unparsable.
// Accepts: true/false, 1/0, yes/no, on/off (case-insensitive).
func (c *Config) GetBool(key string, def bool) bool {
	v := c.Get(key)
	if v == nil {
		return def
	}
	switch b := v.(type) {
	case bool:
		return b
	case string:
		parsed, err := strconv.ParseBool(strings.TrimSpace(b))
		if err == nil {
			return parsed
		}
		switch strings.ToLower(strings.TrimSpace(b)) {
		case "yes", "on", "1":
			return true
		case "no", "off", "0":
			return false
		default:
			return def
		}
	case int:
		return b != 0
	case int64:
		return b != 0
	case float64:
		return b != 0
	default:
		return def
	}
}

// All returns a shallow copy of the underlying map.
func (c *Config) All() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make(map[string]interface{}, len(c.data))
	for k, v := range c.data {
		out[k] = v
	}
	return out
}

// Prefixed returns every key/value whose key begins with prefix, with the
// prefix removed from the returned keys. It is domain-neutral: it has no
// knowledge of databases, cache, or any other concept — callers give it a
// prefix, it gives back a flat map.
//
//	cfg.Prefixed("DB_MYSQL2_") -> {"HOST": "...", "PORT": "3306", ...}
func (c *Config) Prefixed(prefix string) map[string]string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	out := make(map[string]string)
	for k, v := range c.data {
		if strings.HasPrefix(k, prefix) {
			out[strings.TrimPrefix(k, prefix)] = fmt.Sprint(v)
		}
	}
	return out
}
