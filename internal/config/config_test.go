package config_test

import (
	"path/filepath"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/spf13/viper"
	"go.uber.org/zap/zapcore"

	"github.com/hatappi/gomodoro/internal/config"
)

func TestGetConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Cleanup(viper.Reset)

	viper.Set("color.timer_work_font", "#ff8c00")
	viper.Set("log_level", "debug")
	viper.Set("pomodoro.work_sec", 60)

	cfg, err := config.GetConfig()
	if err != nil {
		t.Fatal(err)
	}

	if want := tcell.NewHexColor(0xff8c00); cfg.Color.TimerWorkFont != want {
		t.Errorf("TimerWorkFont = %v, want %v", cfg.Color.TimerWorkFont, want)
	}

	if cfg.LogLevel != zapcore.DebugLevel {
		t.Errorf("LogLevel = %v, want debug", cfg.LogLevel)
	}

	if cfg.Pomodoro.WorkSec != 60 {
		t.Errorf("WorkSec = %d, want 60", cfg.Pomodoro.WorkSec)
	}

	if cfg.Pomodoro.ShortBreakSec != config.DefaultShortBreakSec {
		t.Errorf("ShortBreakSec = %d, want the default", cfg.Pomodoro.ShortBreakSec)
	}

	if want := filepath.Join(home, ".gomodoro"); cfg.Storage.Dir != want {
		t.Errorf("Storage.Dir = %q, want %q", cfg.Storage.Dir, want)
	}
}

func TestExpandHome(t *testing.T) {
	t.Setenv("HOME", "/home/me")

	tests := map[string]string{
		"~":           "/home/me",
		"~/a/b":       "/home/me/a/b",
		"/tmp/~/file": "/tmp/~/file",
		"~other/file": "~other/file",
		"relative":    "relative",
	}

	for path, want := range tests {
		got, err := config.ExpandHome(path)
		if err != nil {
			t.Fatal(err)
		}

		if got != want {
			t.Errorf("ExpandHome(%q) = %q, want %q", path, got, want)
		}
	}
}
