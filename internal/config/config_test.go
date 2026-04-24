package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadReadsDotEnvFile(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	if err := os.WriteFile(envPath, []byte(`
GITHUB_CLIENT_ID=client-from-dotenv
GITHUB_CLIENT_SECRET=secret-from-dotenv
MLIT_SERVER_PATH=/tmp/mlit/server.py
LIBRARY_API_KEY=library-key
`), 0o600); err != nil {
		t.Fatalf("write .env: %v", err)
	}

	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(wd)
	})
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("chdir: %v", err)
	}

	for _, key := range []string{
		"GITHUB_CLIENT_ID",
		"GITHUB_CLIENT_SECRET",
		"MLIT_SERVER_PATH",
		"LIBRARY_API_KEY",
	} {
		value, exists := os.LookupEnv(key)
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("unsetenv %s: %v", key, err)
		}
		t.Cleanup(func() {
			if !exists {
				_ = os.Unsetenv(key)
				return
			}
			_ = os.Setenv(key, value)
		})
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if cfg.GitHubClientID != "client-from-dotenv" {
		t.Fatalf("unexpected client id: %q", cfg.GitHubClientID)
	}
	if cfg.GitHubClientSecret != "secret-from-dotenv" {
		t.Fatalf("unexpected client secret: %q", cfg.GitHubClientSecret)
	}
	if cfg.MLITServerPath != "/tmp/mlit/server.py" {
		t.Fatalf("unexpected MLIT_SERVER_PATH: %q", cfg.MLITServerPath)
	}
	if cfg.MLITAPIKey != "library-key" {
		t.Fatalf("unexpected LIBRARY_API_KEY: %q", cfg.MLITAPIKey)
	}
}
