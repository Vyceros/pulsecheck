package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr bool
	}{
		{"valid", "checks:\n  - name: Go\n    url: https://go.dev\n", false},
		{"broken yaml", "checks: [", true},
		{"no checks", "checks: []\n", true},
		{"no url", "checks:\n  - name: Kura\n", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.yaml")

			if err := os.WriteFile(path, []byte(tt.content), 0o644); err != nil {
				t.Fatal(err)
			}

			_, err := Load(path)

			if (err != nil) != tt.wantErr {
				t.Errorf("Load() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := Load("nope.yaml")
	if err == nil {
		t.Errorf("expected an error for missing file, got nil")
	}
}

func TestDefaultTimeout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	content := "checks:\n  - name: Go\n    url: https://go.dev\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Timeout != 10*time.Second {
		t.Errorf("Timeout = %v, want 10s", cfg.Timeout)
	}
}
