package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Load reads a .env-style file at path and merges KEY=VALUE pairs into the config.
// Missing files are not fatal (matches common local-dev behavior).
// Existing keys are overwritten by file values; call LoadEnv() after Load()
// if OS environment should win.
func (c *Config) Load(path string) error {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("config: open %s: %w", path, err)
	}
	defer f.Close()

	// Parse the whole file first so an invalid line leaves the config
	// untouched (no partial application on error).
	type kv struct{ key, value string }
	var pairs []kv

	scanner := bufio.NewScanner(f)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// Support optional "export KEY=VALUE"
		if strings.HasPrefix(line, "export ") {
			line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		}

		key, value, ok := parseEnvLine(line)
		if !ok {
			return fmt.Errorf("config: invalid line %d in %s: %q", lineNum, path, line)
		}
		pairs = append(pairs, kv{key, value})
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("config: read %s: %w", path, err)
	}

	for _, p := range pairs {
		c.Set(p.key, p.value)
	}
	return nil
}

// LoadEnv merges OS environment variables into the config.
// OS values overwrite existing keys so they win over file values.
func (c *Config) LoadEnv() {
	for _, e := range os.Environ() {
		parts := strings.SplitN(e, "=", 2)
		if len(parts) != 2 {
			continue
		}
		c.Set(parts[0], parts[1])
	}
}

// parseEnvLine splits KEY=VALUE, strips optional surrounding quotes from VALUE.
func parseEnvLine(line string) (key, value string, ok bool) {
	idx := strings.IndexByte(line, '=')
	if idx <= 0 {
		return "", "", false
	}
	key = strings.TrimSpace(line[:idx])
	if key == "" {
		return "", "", false
	}
	value = strings.TrimSpace(line[idx+1:])
	value = unquote(value)
	return key, value, true
}

func unquote(s string) string {
	if len(s) < 2 {
		return s
	}
	if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
		return s[1 : len(s)-1]
	}
	return s
}
