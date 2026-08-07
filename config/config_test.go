package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/vormialabs/vormia-go-core/config"
)

func TestSetGet(t *testing.T) {
	cfg := config.New()
	cfg.Set("APP_NAME", "vormia")
	if cfg.Get("APP_NAME") != "vormia" {
		t.Fatal("Get mismatch")
	}
	if !cfg.Has("APP_NAME") {
		t.Fatal("Has should be true")
	}
}

func TestTypedGetters(t *testing.T) {
	cfg := config.New()
	cfg.Set("PORT", "8080")
	cfg.Set("DEBUG", "true")
	cfg.Set("FLAG", "yes")
	cfg.Set("MISSING_STR", "")

	if cfg.GetString("PORT", "0") != "8080" {
		t.Fatal("GetString")
	}
	if cfg.GetString("NOPE", "fallback") != "fallback" {
		t.Fatal("GetString default")
	}
	if cfg.GetInt("PORT", 0) != 8080 {
		t.Fatal("GetInt")
	}
	if cfg.GetInt("BAD", 9) != 9 {
		t.Fatal("GetInt default")
	}
	if !cfg.GetBool("DEBUG", false) {
		t.Fatal("GetBool true")
	}
	if !cfg.GetBool("FLAG", false) {
		t.Fatal("GetBool yes")
	}
	if cfg.GetBool("NOPE", true) != true {
		t.Fatal("GetBool default")
	}
}

func TestLoadEnvFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	content := `
# comment
APP_ENV=production
export DB_HOST=localhost
DB_PORT="5432"
EMPTY=
QUOTED='hello world'
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg := config.New()
	if err := cfg.Load(path); err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.GetString("APP_ENV", "") != "production" {
		t.Fatal("APP_ENV")
	}
	if cfg.GetString("DB_HOST", "") != "localhost" {
		t.Fatal("DB_HOST")
	}
	if cfg.GetInt("DB_PORT", 0) != 5432 {
		t.Fatal("DB_PORT")
	}
	if cfg.GetString("QUOTED", "") != "hello world" {
		t.Fatal("QUOTED")
	}
}

func TestLoadMissingFileNotFatal(t *testing.T) {
	cfg := config.New()
	if err := cfg.Load(filepath.Join(t.TempDir(), "nope.env")); err != nil {
		t.Fatalf("missing file should be ok: %v", err)
	}
}

func TestLoadEnvOverrides(t *testing.T) {
	cfg := config.New()
	cfg.Set("TEST_OVERRIDE_KEY", "from-file")
	t.Setenv("TEST_OVERRIDE_KEY", "from-os")
	cfg.LoadEnv()
	if cfg.GetString("TEST_OVERRIDE_KEY", "") != "from-os" {
		t.Fatal("OS env should win")
	}
}

func TestRequire(t *testing.T) {
	cfg := config.New()
	cfg.Set("A", "1")
	cfg.Set("B", "")
	err := cfg.Require("A", "B", "C")
	if err == nil {
		t.Fatal("expected require error")
	}
	if err := cfg.Require("A"); err != nil {
		t.Fatalf("A present: %v", err)
	}
}

func TestInvalidLine(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	_ = os.WriteFile(path, []byte("NOT_A_VALID_LINE\n"), 0644)
	cfg := config.New()
	if err := cfg.Load(path); err == nil {
		t.Fatal("expected invalid line error")
	}
}

func TestAll(t *testing.T) {
	cfg := config.New()
	cfg.Set("X", 1)
	all := cfg.All()
	if all["X"] != 1 {
		t.Fatal("All")
	}
	all["X"] = 2
	if cfg.Get("X") != 1 {
		t.Fatal("All should be a copy")
	}
}

func TestPrefixed(t *testing.T) {
	os.Setenv("DB_HOST", "bare-default") // the "default" connection
	os.Setenv("DB_MYSQL2_HOST", "mysql2-host")
	os.Setenv("DB_MYSQL2_PORT", "3306")
	t.Cleanup(func() {
		os.Unsetenv("DB_HOST")
		os.Unsetenv("DB_MYSQL2_HOST")
		os.Unsetenv("DB_MYSQL2_PORT")
	})

	c := config.New()
	c.LoadEnv()

	g := c.Prefixed("DB_MYSQL2_")

	if g["HOST"] != "mysql2-host" {
		t.Fatalf("HOST: got %q want mysql2-host", g["HOST"])
	}
	if g["PORT"] != "3306" {
		t.Fatalf("PORT: got %q want 3306", g["PORT"])
	}
	// Isolation: the bare DB_HOST must NOT bleed into the mysql2 group.
	if g["HOST"] == "bare-default" {
		t.Fatal("bare DB_HOST leaked into DB_MYSQL2_ group")
	}
}
