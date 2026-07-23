package config

import (
	"fmt"
	"strings"
)

// Require checks that every key exists and has a non-empty string value.
// Returns a single error listing all missing keys, or nil when all present.
func (c *Config) Require(keys ...string) error {
	var missing []string
	for _, key := range keys {
		v := c.Get(key)
		if v == nil {
			missing = append(missing, key)
			continue
		}
		if s, ok := v.(string); ok && strings.TrimSpace(s) == "" {
			missing = append(missing, key)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return fmt.Errorf("config: missing required keys: %s", strings.Join(missing, ", "))
}
