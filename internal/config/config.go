package config

import (
	"os"
	"strconv"
	"time"
)

// Keys used in .env and process environment (prefix SOLPRAIA_).
const (
	EnvFileKey      = "SOLPRAIA_ENV_FILE"
	BaseURLKey      = "SOLPRAIA_BASE_URL"
	ScenarioKey     = "SOLPRAIA_SCENARIO"
	VUsKey          = "SOLPRAIA_VUS"
	DurationKey     = "SOLPRAIA_DURATION"
	ThinkMinKey     = "SOLPRAIA_THINK_MIN"
	ThinkMaxKey     = "SOLPRAIA_THINK_MAX"
	HTTPTimeoutKey  = "SOLPRAIA_HTTP_TIMEOUT"
)

// Defaults match local solpraia-rust dev.
const (
	DefaultEnvFile     = ".env"
	DefaultBaseURL     = "http://127.0.0.1:8002"
	DefaultScenario    = "smoke"
	DefaultVUs         = 5
	DefaultDuration    = 15 * time.Second
	DefaultThinkMin    = 0
	DefaultThinkMax    = 100 * time.Millisecond
	DefaultHTTPTimeout = 30 * time.Second
)

// Load reads envFilePath when non-empty; otherwise DefaultEnvFile (".env").
// SOLPRAIA_ENV_FILE in the shell (export antes do comando) também pode indicar o arquivo — veja cmd/solpraia-load.
func Load(envFilePath string) error {
	if envFilePath == "" {
		envFilePath = DefaultEnvFile
	}
	return LoadEnvFile(envFilePath)
}

// BaseURL returns the API origin (no trailing slash).
func BaseURL() string {
	return envOr(BaseURLKey, DefaultBaseURL)
}

// Scenario returns builtin name or path to a scenario file.
func Scenario() string {
	return envOr(ScenarioKey, DefaultScenario)
}

// VUs returns virtual user count.
func VUs() int {
	return envInt(VUsKey, DefaultVUs)
}

// Duration returns total test duration.
func Duration() time.Duration {
	return envDuration(DurationKey, DefaultDuration)
}

// ThinkMin returns minimum pause between iterations per VU.
func ThinkMin() time.Duration {
	return envDuration(ThinkMinKey, DefaultThinkMin)
}

// ThinkMax returns maximum pause between iterations per VU.
func ThinkMax() time.Duration {
	return envDuration(ThinkMaxKey, DefaultThinkMax)
}

// HTTPTimeout returns per-request client timeout.
func HTTPTimeout() time.Duration {
	return envDuration(HTTPTimeoutKey, DefaultHTTPTimeout)
}

// ResolveEnvFilePath reads --env-file from argv without using the flag package.
func ResolveEnvFilePath(args []string) string {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--env-file" && i+1 < len(args) {
			return args[i+1]
		}
		if path, ok := stringsCutPrefix(arg, "--env-file="); ok {
			return path
		}
	}
	return ""
}

func stringsCutPrefix(s, prefix string) (string, bool) {
	if len(s) < len(prefix) || s[:len(prefix)] != prefix {
		return "", false
	}
	return s[len(prefix):], true
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return n
}

func envDuration(key string, fallback time.Duration) time.Duration {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return fallback
	}
	return d
}