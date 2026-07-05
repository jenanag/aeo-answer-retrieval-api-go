package config

import (
	"log/slog"
	"testing"
	"time"
)

func TestLoadDefaultsAndOverrides(t *testing.T) {
	t.Setenv("PORT", "9090")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("APP_ENV", "test")
	t.Setenv("READ_TIMEOUT", "2s")
	t.Setenv("WRITE_TIMEOUT", "3s")
	t.Setenv("PROVIDER_CALL_TIMEOUT", "4s")
	t.Setenv("MAX_REQUEST_BODY_BYTES", "1024")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Port != "9090" || cfg.AppEnv != "test" || cfg.LogLevel != slog.LevelDebug {
		t.Fatalf("unexpected cfg identity: %+v", cfg)
	}
	if cfg.ReadTimeout != 2*time.Second || cfg.WriteTimeout != 3*time.Second || cfg.ProviderCallTimeout != 4*time.Second || cfg.MaxRequestBodyBytes != 1024 {
		t.Fatalf("unexpected cfg timing/body: %+v", cfg)
	}
}

func TestLoadErrors(t *testing.T) {
	t.Run("bad log level", func(t *testing.T) {
		t.Setenv("LOG_LEVEL", "verbose")
		if _, err := Load(); err == nil {
			t.Fatal("Load() error = nil, want error")
		}
	})
	t.Run("bad duration", func(t *testing.T) {
		t.Setenv("READ_TIMEOUT", "nope")
		if _, err := Load(); err == nil {
			t.Fatal("Load() error = nil, want error")
		}
	})
	t.Run("bad max body", func(t *testing.T) {
		t.Setenv("MAX_REQUEST_BODY_BYTES", "0")
		if _, err := Load(); err == nil {
			t.Fatal("Load() error = nil, want error")
		}
	})
}
