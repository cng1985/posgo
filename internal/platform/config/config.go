package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	common "git.nbsaas.com/cng1985/go-common/config"
	"gopkg.in/yaml.v3"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	App struct {
		Name string
		Data string `yaml:"data_dir"`
	}
	Server struct {
		Host     string
		Port     int
		Header   time.Duration `yaml:"read_header_timeout"`
		Idle     time.Duration `yaml:"idle_timeout"`
		Shutdown time.Duration `yaml:"shutdown_timeout"`
		Timeout  time.Duration `yaml:"request_timeout"`
		HeadMax  int           `yaml:"max_header_bytes"`
		Max      int64         `yaml:"max_body_bytes"`
		Proxies  []string      `yaml:"trusted_proxies"`
	}
	Auth struct {
		Enabled bool
		TTL     time.Duration `yaml:"session_ttl"`
		Secure  bool          `yaml:"cookie_secure"`
	}
	Logging            common.LoggingConfig
	Database           common.DatabaseConfig
	Base, Dir, Profile string `yaml:"-"`
	Demo               bool   `yaml:"-"`
}

func path(root, p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(root, p)
}
func read(file string, out any) error {
	b, e := os.ReadFile(file)
	if e != nil {
		return e
	}
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if dec.Decode(out) != nil || dec.Decode(new(any)) != io.EOF {
		return fmt.Errorf("配置文件无效或含未知字段 %s", filepath.Base(file))
	}
	return nil
}
func Load(args []string) (*Config, error) {
	c := new(Config)
	f := flag.NewFlagSet("posgo", flag.ContinueOnError)
	base := f.String("base-dir", os.Getenv("APP_BASE_DIR"), "base directory")
	dir := f.String("config-dir", os.Getenv("APP_CONFIG_DIR"), "configuration directory")
	data := f.String("data-dir", os.Getenv("APP_DATA_DIR"), "data directory")
	profile := f.String("profile", os.Getenv("APP_PROFILE"), "dev/pro")
	if e := f.Parse(args); e != nil {
		return nil, e
	}
	if f.NArg() != 0 || (*profile != "" && *profile != "dev" && *profile != "pro") {
		return nil, errors.New("invalid profile or arguments")
	}
	root, e := filepath.Abs(*base)
	if e != nil {
		return nil, e
	}
	if *dir == "" {
		*dir = "configs"
	}
	c.Base = root
	c.Dir = path(root, *dir)
	c.Profile = *profile
	if e = read(filepath.Join(c.Dir, "application.yaml"), c); e != nil {
		return nil, e
	}
	if *profile != "" {
		if e = read(filepath.Join(c.Dir, "application-"+*profile+".yaml"), c); e != nil {
			return nil, e
		}
	}
	s := &c.Server
	if addr := os.Getenv("POS_ADDR"); addr != "" {
		h, p, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		s.Host = h
		s.Port, _ = strconv.Atoi(p)
	}
	for name, dest := range map[string]any{"NAME": &c.App.Name, "SERVER_HOST": &s.Host, "SERVER_PORT": &s.Port, "SERVER_READ_HEADER_TIMEOUT": &s.Header, "SERVER_IDLE_TIMEOUT": &s.Idle, "SERVER_REQUEST_TIMEOUT": &s.Timeout, "SERVER_SHUTDOWN_TIMEOUT": &s.Shutdown, "SERVER_MAX_HEADER_BYTES": &s.HeadMax, "SERVER_MAX_BODY_BYTES": &s.Max, "SERVER_TRUSTED_PROXIES": &s.Proxies, "AUTH_ENABLED": &c.Auth.Enabled, "AUTH_SESSION_TTL": &c.Auth.TTL, "LOGGING_LEVEL": &c.Logging.Level, "LOGGING_FORMAT": &c.Logging.Format} {
		if v, ok := os.LookupEnv("APP_" + name); ok {
			switch p := dest.(type) {
			case *string:
				*p = v
			case *time.Duration:
				*p, e = time.ParseDuration(v)
			default:
				e = json.Unmarshal([]byte(v), p)
			}
			if v == "" || v == "null" || e != nil {
				return nil, fmt.Errorf("invalid APP_%s", name)
			}
		}
	}
	if *data != "" {
		c.App.Data = *data
	}
	if c.App.Data == "" || c.App.Name == "" || s.Host == "" || s.Port < 1 || s.Port > 65535 || s.Header <= 0 || s.Idle <= 0 || s.Timeout <= 0 || s.Shutdown <= 0 || s.Max < 1 || s.HeadMax < 1 || !c.Auth.Enabled || c.Auth.TTL < time.Second || !valid(c.Logging.Level, "debug", "info", "warn", "error") || !valid(c.Logging.Format, "text", "json") {
		return nil, errors.New("invalid application configuration")
	}
	c.App.Data = path(root, c.App.Data)
	c.Demo = os.Getenv("POS_DEMO") == "1"
	if c.Demo && (*profile == "pro" || net.ParseIP(s.Host) == nil || !net.ParseIP(s.Host).IsLoopback()) {
		return nil, errors.New("demo requires local development")
	}
	if e = c.database(); e != nil {
		return nil, e
	}
	return c, nil
}
func valid(v string, choices ...string) bool {
	for _, s := range choices {
		if v == s {
			return true
		}
	}
	return false
}
func (c *Config) database() error {
	d := &c.Database
	file := d.ConfigFile
	if v, ok := os.LookupEnv("GITGO_DB_CONFIG"); ok && v != "" {
		file = v
	}
	if file != "" {
		var cfg struct{ Database common.DatabaseConfig }
		if err := read(path(c.Dir, file), &cfg); err != nil {
			return err
		}
		if cfg.Database.ConfigFile != "" {
			return errors.New("nested database config")
		}
		*d = cfg.Database
	}
	if driver, ok := os.LookupEnv("GITGO_DB_DRIVER"); ok && driver != d.Driver {
		if file != "" && os.Getenv("GITGO_DB_DSN") == "" {
			return errors.New("driver override requires DSN")
		}
		d.Driver = driver
		d.DSN = ""
		d.Pool = common.PoolConfig{}
	}
	if !valid(d.Driver, "sqlite", "postgres", "mysql", "sqlserver") || d.MaxOpenConns != nil || d.MaxIdleConns != nil || d.ConnMaxLifetime != "" || d.DataDir != "" {
		return errors.New("invalid database driver or legacy field")
	}
	if v, ok := os.LookupEnv("GITGO_DB_DSN"); ok {
		if v == "" {
			return errors.New("empty DSN")
		}
		d.DSN = v
	}
	if v, ok := os.LookupEnv("GITGO_DB_PASSWORD"); ok {
		if v == "" {
			return errors.New("empty password")
		}
		switch d.Driver {
		case "mysql":
			d.MySQL.Password = v
		case "postgres":
			d.Postgres.Password = v
		case "sqlserver":
			d.SQLServer.Password = v
		}
	}
	if c.Demo {
		if d.Driver != "sqlite" || d.DSN != "" {
			return errors.New("demo requires isolated SQLite")
		}
		d.SQLite.Path = "demo.db"
	}
	if d.Driver == "sqlite" && d.DSN == "" {
		p := d.SQLite.Path
		if p == "" {
			return errors.New("sqlite.path required")
		}
		if p != ":memory:" && !strings.HasPrefix(p, "file:") {
			d.SQLite.Path = path(c.App.Data, p)
			if filepath.Base(d.SQLite.Path) == "demo.db" && !c.Demo {
				return errors.New("demo.db is reserved")
			}
			if !c.Demo && p == "app.db" {
				if _, err := os.Stat(filepath.Join(c.Base, "posgo.db")); err == nil {
					if _, e := os.Stat(d.SQLite.Path); os.IsNotExist(e) {
						return errors.New("legacy posgo.db detected: migrate offline before startup")
					}
				}
			}
		}
	}
	return nil
}
