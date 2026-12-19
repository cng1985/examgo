package config

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

type Server struct {
	Host       string        `yaml:"host"`
	Port       int           `yaml:"port"`
	Addr       string        `yaml:"-"`
	ReadHeader time.Duration `yaml:"read_header_timeout"`
	Idle       time.Duration `yaml:"idle_timeout"`
	MaxHeader  int           `yaml:"max_header_bytes"`
	Shutdown   time.Duration `yaml:"shutdown_timeout"`
	Timeout    time.Duration `yaml:"request_timeout"`
	MaxBody    int64         `yaml:"max_body_bytes"`
	Trusted    []string      `yaml:"trusted_proxies"`
}

func (c *Config) settings(addr string) error {
	s := &c.Server
	for k, p := range map[string]*string{"APP_NAME": &c.App.Name, "APP_SERVER_HOST": &s.Host, "APP_LOGGING_LEVEL": &c.Logging.Level, "APP_LOGGING_FORMAT": &c.Logging.Format} {
		if v, ok := os.LookupEnv(k); ok {
			*p = v
		}
		if strings.TrimSpace(*p) == "" {
			return errors.New("empty " + k)
		}
	}
	for k, p := range map[string]*time.Duration{"APP_SERVER_IDLE_TIMEOUT": &s.Idle, "APP_SERVER_SHUTDOWN_TIMEOUT": &s.Shutdown, "APP_SERVER_READ_HEADER_TIMEOUT": &s.ReadHeader, "APP_SERVER_REQUEST_TIMEOUT": &s.Timeout, "APP_AUTH_SESSION_TTL": &c.Auth.TTL} {
		if v, ok := os.LookupEnv(k); ok {
			d, e := time.ParseDuration(v)
			if e != nil {
				return errors.New("invalid " + k)
			}
			*p = d
		}
		if *p < time.Second {
			return errors.New("invalid " + k)
		}
	}
	for k, p := range map[string]*int{"APP_SERVER_PORT": &s.Port, "APP_SERVER_MAX_HEADER_BYTES": &s.MaxHeader} {
		if v, ok := os.LookupEnv(k); ok {
			n, e := strconv.Atoi(v)
			if e != nil {
				return errors.New("invalid " + k)
			}
			*p = n
		}
		if *p < 1 {
			return errors.New("invalid " + k)
		}
	}
	if s.Port > 65535 {
		return errors.New("invalid port")
	}
	if v, ok := os.LookupEnv("APP_SERVER_MAX_BODY_BYTES"); ok {
		n, e := strconv.ParseInt(v, 10, 64)
		if e != nil {
			return e
		}
		s.MaxBody = n
	}
	if s.MaxBody < 1 {
		return errors.New("invalid body limit")
	}
	if v, ok := os.LookupEnv("APP_SERVER_TRUSTED_PROXIES"); ok {
		if json.Unmarshal([]byte(v), &s.Trusted) != nil {
			return errors.New("invalid trusted proxies")
		}
	}
	if v, ok := os.LookupEnv("APP_AUTH_ENABLED"); ok {
		if v != "true" {
			return errors.New("authentication is required")
		}
		c.Auth.Enabled = true
	}
	if !c.Auth.Enabled {
		return errors.New("authentication is required")
	}
	if c.Logging.Format != "json" && c.Logging.Format != "text" {
		return errors.New("invalid logging format")
	}
	var level slog.Level
	if level.UnmarshalText([]byte(c.Logging.Level)) != nil {
		return errors.New("invalid logging level")
	}
	s.Addr = net.JoinHostPort(s.Host, strconv.Itoa(s.Port))
	if addr != "" {
		s.Addr = addr
	}
	return nil
}
