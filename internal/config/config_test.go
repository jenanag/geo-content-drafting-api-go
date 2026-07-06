package config

import (
	"log/slog"
	"testing"
	"time"
)

func TestLoadDefaultsAndOverrides(t *testing.T) {
	t.Setenv("PORT", "9090")
	t.Setenv("APP_ENV", "test")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("READ_TIMEOUT", "2s")
	t.Setenv("WRITE_TIMEOUT", "3s")
	t.Setenv("PROVIDER_CALL_TIMEOUT", "4s")
	t.Setenv("MAX_REQUEST_BODY_BYTES", "2048")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Port != "9090" || cfg.AppEnv != "test" || cfg.LogLevel != slog.LevelDebug {
		t.Fatalf("unexpected config %#v", cfg)
	}
	if cfg.ReadTimeout != 2*time.Second || cfg.WriteTimeout != 3*time.Second || cfg.ProviderCallTimeout != 4*time.Second || cfg.MaxRequestBodyBytes != 2048 {
		t.Fatalf("unexpected durations/body size %#v", cfg)
	}
}

func TestLoadValidationErrors(t *testing.T) {
	t.Run("bad log level", func(t *testing.T) {
		t.Setenv("LOG_LEVEL", "verbose")
		if _, err := Load(); err == nil {
			t.Fatal("expected log level error")
		}
	})
	t.Run("bad duration", func(t *testing.T) {
		t.Setenv("READ_TIMEOUT", "nope")
		if _, err := Load(); err == nil {
			t.Fatal("expected duration error")
		}
	})
	t.Run("nonpositive duration", func(t *testing.T) {
		t.Setenv("WRITE_TIMEOUT", "0s")
		if _, err := Load(); err == nil {
			t.Fatal("expected nonpositive duration error")
		}
	})
	t.Run("bad body size", func(t *testing.T) {
		t.Setenv("MAX_REQUEST_BODY_BYTES", "nope")
		if _, err := Load(); err == nil {
			t.Fatal("expected integer error")
		}
	})
	t.Run("nonpositive body size", func(t *testing.T) {
		t.Setenv("MAX_REQUEST_BODY_BYTES", "0")
		if _, err := Load(); err == nil {
			t.Fatal("expected body size error")
		}
	})
}

func TestParseLogLevelAliases(t *testing.T) {
	for value, want := range map[string]slog.Level{"info": slog.LevelInfo, "warn": slog.LevelWarn, "warning": slog.LevelWarn, "error": slog.LevelError} {
		got, err := parseLogLevel(value)
		if err != nil || got != want {
			t.Fatalf("parseLogLevel(%q) = %v, %v", value, got, err)
		}
	}
}
