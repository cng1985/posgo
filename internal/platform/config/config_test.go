package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLayering(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "conf")
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	write := func(name, src string) {
		t.Helper()
		if e := os.WriteFile(filepath.Join(dir, name), []byte(src), 0600); e != nil {
			t.Fatal(e)
		}
	}
	data, e := os.ReadFile("../../../configs/application.yaml")
	if e != nil {
		t.Fatal(e)
	}
	write("application.yaml", string(data))
	write("application-dev.yaml", "server:\n  port: 9090\ndatabase:\n  config_file: local.yaml\n")
	write("local.yaml", "database:\n  driver: sqlite\n  sqlite: {path: test.db}\n")
	t.Setenv("APP_BASE_DIR", base)
	t.Setenv("APP_CONFIG_DIR", "conf")
	t.Setenv("APP_DATA_DIR", "first")
	t.Setenv("APP_PROFILE", "dev")
	t.Setenv("POS_DEMO", "0")
	t.Setenv("APP_SERVER_PORT", "9091")
	args := []string{"--data-dir", "second"}
	c, e := Load(args)
	if e != nil || c.Server.Port != 9091 || c.Database.SQLite.Path != filepath.Join(base, "second", "test.db") {
		t.Fatal(e)
	}
	for _, src := range []string{"database: {config_file: second.yaml}", "database: {driver: invalid}", "unknown: 1", "database: ["} {
		write("local.yaml", src)
		if _, e = Load(args); e == nil {
			t.Fatal(src)
		}
	}
	write("application-dev.yaml", "auth: {enabled: false}")
	if _, e = Load(args); e == nil {
		t.Fatal("ignored false")
	}
	if _, e = Load([]string{"--profile", "unknown"}); e == nil {
		t.Fatal("profile")
	}
	write("application-dev.yaml", "database:\n  sqlite: {path: ':memory:'}\n")
	c, e = Load(args)
	if e != nil || c.Database.SQLite.Path != ":memory:" {
		t.Fatal(e)
	}
}
