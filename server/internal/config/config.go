// Package config reads the server configuration from environment variables.
package config

import (
	"fmt"
	"net/netip"
	"strings"
	"time"

	"github.com/kelseyhightower/envconfig"
)

// CIDRs is a comma-separated list of CIDR prefixes from an environment variable.
type CIDRs []netip.Prefix

func (c *CIDRs) Decode(value string) error {
	if strings.TrimSpace(value) == "" {
		*c = nil
		return nil
	}
	parts := strings.Split(value, ",")
	out := make([]netip.Prefix, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		pfx, err := netip.ParsePrefix(p)
		if err != nil {
			return fmt.Errorf("invalid CIDR %q: %w", p, err)
		}
		out = append(out, pfx)
	}
	*c = out
	return nil
}

type Config struct {
	Port         int           `envconfig:"SERVER_PORT" default:"8080"`
	ReadTimeout  time.Duration `envconfig:"SERVER_READ_TIMEOUT" default:"10s"`
	WriteTimeout time.Duration `envconfig:"SERVER_WRITE_TIMEOUT" default:"10s"`
	IdleTimeout  time.Duration `envconfig:"SERVER_IDLE_TIMEOUT" default:"60s"`
	Env          string        `envconfig:"SERVER_ENV" default:"development"`
	LogLevel     string        `envconfig:"LOG_LEVEL" default:"info"`
	// DataDir holds the SQLite database and the blob directory.
	DataDir string `envconfig:"SERVER_DATA_DIR" default:"data"`
	// PublicURL is the base for links handed back to the CLI, like
	// https://kubin.example.com. Empty means taken from the request.
	PublicURL        string        `envconfig:"SERVER_PUBLIC_URL"`
	MaxUploadBytes   int64         `envconfig:"SERVER_MAX_UPLOAD_BYTES" default:"67108864"`
	MaxUnpackedBytes int64         `envconfig:"SERVER_MAX_UNPACKED_BYTES" default:"1073741824"`
	// MaxStorageBytes caps total stored blob bytes (tarballs and logs). Zero disables the limit.
	MaxStorageBytes int64         `envconfig:"SERVER_MAX_STORAGE_BYTES" default:"0"`
	UploadTimeout   time.Duration `envconfig:"SERVER_UPLOAD_TIMEOUT" default:"5m"`
	// UploadRate is uploads per client IP per hour. Zero disables the limit.
	UploadRate      int           `envconfig:"SERVER_UPLOAD_RATE" default:"30"`
	UploadBurst     int           `envconfig:"SERVER_UPLOAD_BURST" default:"10"`
	TrustedProxies  CIDRs         `envconfig:"SERVER_TRUSTED_PROXIES"`
	SnapshotTTL     time.Duration `envconfig:"SERVER_SNAPSHOT_TTL" default:"168h"`
	SnapshotMaxTTL  time.Duration `envconfig:"SERVER_SNAPSHOT_MAX_TTL" default:"720h"`
	CleanupInterval time.Duration `envconfig:"SERVER_CLEANUP_INTERVAL" default:"10m"`
}

func Load() (Config, error) {
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}
	if cfg.MaxStorageBytes < 0 {
		return Config{}, fmt.Errorf("SERVER_MAX_STORAGE_BYTES must be non-negative, got %d", cfg.MaxStorageBytes)
	}
	if cfg.SnapshotTTL <= 0 {
		return Config{}, fmt.Errorf("SERVER_SNAPSHOT_TTL must be positive, got %s", cfg.SnapshotTTL)
	}
	if cfg.SnapshotMaxTTL <= 0 {
		return Config{}, fmt.Errorf("SERVER_SNAPSHOT_MAX_TTL must be positive, got %s", cfg.SnapshotMaxTTL)
	}
	if cfg.SnapshotTTL > cfg.SnapshotMaxTTL {
		return Config{}, fmt.Errorf("SERVER_SNAPSHOT_TTL (%s) must not exceed SERVER_SNAPSHOT_MAX_TTL (%s)", cfg.SnapshotTTL, cfg.SnapshotMaxTTL)
	}
	if cfg.CleanupInterval <= 0 {
		return Config{}, fmt.Errorf("SERVER_CLEANUP_INTERVAL must be positive, got %s", cfg.CleanupInterval)
	}
	return cfg, nil
}

func (c Config) Production() bool {
	return c.Env == "production"
}
