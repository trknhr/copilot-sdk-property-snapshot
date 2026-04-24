package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port               string
	AppBaseURL         string
	GitHubClientID     string
	GitHubClientSecret string
	GitHubCallbackURL  string
	SessionCookieName  string
	SessionSecure      bool
	CopilotModel       string
	CopilotFallbacks   []string
	CopilotCLIURL      string
	CopilotCLIPath     string
	CopilotLogLevel    string
	CopilotLogRaw      bool
	MLITPythonPath     string
	MLITServerPath     string
	MLITAPIKey         string
	MLITLogLevel       string
	MLITTimeout        time.Duration
	GSIGeocoderURL     string
	RequestTimeout     time.Duration
}

func Load() (Config, error) {
	loadDotEnv()

	port := envDefault("PORT", "8080")
	baseURL := strings.TrimRight(envDefault("APP_BASE_URL", "http://localhost:"+port), "/")
	callbackURL := envDefault("GITHUB_CALLBACK_URL", baseURL+"/auth/callback")
	timeout, err := time.ParseDuration(envDefault("REQUEST_TIMEOUT", "90s"))
	if err != nil {
		return Config{}, fmt.Errorf("parse REQUEST_TIMEOUT: %w", err)
	}
	mlitTimeout, err := time.ParseDuration(envDefault("MLIT_TIMEOUT", "120s"))
	if err != nil {
		return Config{}, fmt.Errorf("parse MLIT_TIMEOUT: %w", err)
	}

	cfg := Config{
		Port:               port,
		AppBaseURL:         baseURL,
		GitHubClientID:     os.Getenv("GITHUB_CLIENT_ID"),
		GitHubClientSecret: os.Getenv("GITHUB_CLIENT_SECRET"),
		GitHubCallbackURL:  callbackURL,
		SessionCookieName:  envDefault("SESSION_COOKIE_NAME", "property_snapshot_session"),
		SessionSecure:      strings.HasPrefix(baseURL, "https://") || strings.HasPrefix(callbackURL, "https://"),
		CopilotModel:       envDefault("COPILOT_MODEL", "gpt-5"),
		CopilotFallbacks:   csvEnvDefault("COPILOT_FALLBACK_MODELS", "gpt-4.1"),
		CopilotCLIURL:      os.Getenv("COPILOT_CLI_URL"),
		CopilotCLIPath:     os.Getenv("COPILOT_CLI_PATH"),
		CopilotLogLevel:    envDefault("COPILOT_LOG_LEVEL", "error"),
		CopilotLogRaw:      boolEnvDefault("COPILOT_LOG_RAW_OUTPUT", false),
		MLITPythonPath:     envDefault("MLIT_PYTHON_PATH", "python3"),
		MLITServerPath:     os.Getenv("MLIT_SERVER_PATH"),
		MLITAPIKey:         os.Getenv("LIBRARY_API_KEY"),
		MLITLogLevel:       envDefault("MLIT_LOG_LEVEL", "WARNING"),
		MLITTimeout:        mlitTimeout,
		GSIGeocoderURL:     envDefault("GSI_GEOCODER_URL", "https://msearch.gsi.go.jp/address-search/AddressSearch"),
		RequestTimeout:     timeout,
	}

	var missing []string
	for _, item := range []struct {
		name  string
		value string
	}{
		{name: "GITHUB_CLIENT_ID", value: cfg.GitHubClientID},
		{name: "GITHUB_CLIENT_SECRET", value: cfg.GitHubClientSecret},
		{name: "MLIT_SERVER_PATH", value: cfg.MLITServerPath},
		{name: "LIBRARY_API_KEY", value: cfg.MLITAPIKey},
	} {
		if strings.TrimSpace(item.value) == "" {
			missing = append(missing, item.name)
		}
	}
	if len(missing) > 0 {
		return Config{}, fmt.Errorf("missing required environment variables: %s", strings.Join(missing, ", "))
	}

	if cfg.CopilotCLIPath != "" {
		cfg.CopilotCLIPath = filepath.Clean(cfg.CopilotCLIPath)
	}
	cfg.MLITServerPath = filepath.Clean(cfg.MLITServerPath)

	if !filepath.IsAbs(cfg.MLITServerPath) {
		return Config{}, errors.New("MLIT_SERVER_PATH must be an absolute path")
	}

	return cfg, nil
}

func (c Config) Addr() string {
	return ":" + c.Port
}

func envDefault(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func csvEnvDefault(key, fallback string) []string {
	value := envDefault(key, fallback)
	raw := strings.Split(value, ",")
	items := make([]string, 0, len(raw))
	for _, item := range raw {
		trimmed := strings.TrimSpace(item)
		if trimmed != "" {
			items = append(items, trimmed)
		}
	}
	return items
}

func boolEnvDefault(key string, fallback bool) bool {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	switch strings.ToLower(value) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}

func loadDotEnv() {
	// Keep explicit shell exports highest priority and fill missing values from local files.
	_ = godotenv.Load(".env.local")
	_ = godotenv.Load(".env")
}
