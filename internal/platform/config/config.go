package config

import (
	"errors"
	"flag"
	common "git.nbsaas.com/cng1985/go-common/config"
	"gopkg.in/yaml.v3"
	"io"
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
	} `yaml:"app"`
	Server Server `yaml:"server"`
	Auth   struct {
		Enabled bool
		TTL     time.Duration `yaml:"session_ttl"`
	} `yaml:"auth"`
	Logging   struct{ Level, Format string } `yaml:"logging"`
	Migration struct {
		Auto bool `yaml:"auto"`
	} `yaml:"migration"`
	Database common.DatabaseConfig `yaml:"database"`
	Demo     bool                  `yaml:"-"`
	DataDir  string                `yaml:"-"`
	Profile  string                `yaml:"-"`
}

func env(keys ...string) string {
	for _, k := range keys {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	return ""
}
func path(base, p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(base, p)
}
func read(file string, dst any) error {
	f, e := os.Open(file)
	if e != nil {
		return e
	}
	defer f.Close()
	dec := yaml.NewDecoder(f)
	dec.KnownFields(true)
	if dec.Decode(dst) != nil || dec.Decode(new(any)) != io.EOF {
		return errors.New("invalid configuration: " + filepath.Base(file))
	}
	return nil
}
func Load(args []string) (Config, error) {
	var c Config
	fs := flag.NewFlagSet("examgo", flag.ContinueOnError)
	base := fs.String("base-dir", env("APP_BASE_DIR"), "")
	dir := fs.String("config-dir", env("APP_CONFIG_DIR"), "")
	data := fs.String("data-dir", env("APP_DATA_DIR"), "")
	profile := fs.String("profile", env("APP_PROFILE"), "")
	addr := fs.String("addr", env("SERVER_ADDR", "ADDR"), "")
	if e := fs.Parse(args); e != nil {
		return c, e
	}
	root, e := filepath.Abs(*base)
	if e != nil {
		return c, e
	}
	if *dir == "" {
		*dir = "configs"
	}

	folder := path(root, *dir)

	c.Profile = *profile
	if e = read(filepath.Join(folder, "application.yaml"), &c); e != nil {
		return c, e
	}
	if *profile != "" {
		if *profile != "dev" && *profile != "pro" {
			return c, errors.New("invalid profile")
		}
		if e = read(filepath.Join(folder, "application-"+*profile+".yaml"), &c); e != nil {
			return c, e
		}
	}
	if *data == "" {
		*data = c.App.Data
	}
	if *data == "" {
		*data = "data"
	}
	c.DataDir = path(root, *data)
	if e = c.settings(*addr); e != nil {
		return c, e
	}
	if v := env("APP_AUTO_MIGRATE"); v != "" {
		c.Migration.Auto, e = strconv.ParseBool(v)
		if e != nil {
			return c, e
		}
	}
	c.Demo = env("EXAM_DEMO") == "1"
	if c.Demo && *profile == "pro" {
		return c, errors.New("demo disabled in production")
	}
	db := &c.Database
	file := env("GITGO_DB_CONFIG")
	if file == "" {
		file = db.ConfigFile
	}
	if file != "" {
		if filepath.Base(file) != file {
			return c, errors.New("database file must be in configs")
		}
		var extra struct {
			Database common.DatabaseConfig `yaml:"database"`
		}
		if e = read(filepath.Join(folder, file), &extra); e != nil {
			return c, e
		}
		*db = extra.Database
	}
	driver := strings.ToLower(strings.TrimSpace(env("GITGO_DB_DRIVER", "DB_DRIVER")))
	dsn := strings.TrimSpace(env("GITGO_DB_DSN", "DB_DSN"))
	if driver == "sqlite3" {
		driver = "sqlite"
	}
	if driver != "" && driver != db.Driver {
		if file != "" && dsn == "" {
			return c, errors.New("switching database file driver requires GITGO_DB_DSN")
		}
		db.Driver = driver
		db.DSN = ""
		db.Pool = common.PoolConfig{}
		db.MaxOpenConns = nil
		db.MaxIdleConns = nil
		db.ConnMaxLifetime = ""
	}
	if dsn != "" {
		if driver == "" && db.Driver == "sqlite" && env("DB_DSN") != "" {
			return c, errors.New("DB_DSN requires DB_DRIVER")
		}
		db.DSN = dsn
	}
	if pw := env("GITGO_DB_PASSWORD"); pw != "" {
		db.MySQL.Password = pw
		db.Postgres.Password = pw
		db.PostgreSQL.Password = pw
		db.SQLServer.Password = pw
	}
	if db.Driver == "sqlite" && db.DSN == "" {
		p := db.SQLite.Path
		if c.Demo {
			p = "demo.db"
		}
		if legacy := env("DB_PATH"); legacy != "" {
			db.DSN = legacy
		} else if p != "" && p != ":memory:" && !strings.HasPrefix(p, "file:") {
			db.SQLite.Path = path(c.DataDir, p)
		} else {
			db.SQLite.Path = p
		}
	}
	if _, e = db.ConnectionString(); e != nil {
		return c, errors.New("invalid database driver or connection settings")
	}
	return c, nil
}
