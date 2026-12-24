package config

import (
	"os"
	"strconv"
	"strings"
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
	HTTPTimeoutKey     = "SOLPRAIA_HTTP_TIMEOUT"
	AgentPasswordKey   = "SOLPRAIA_AGENT_PASSWORD"
	AgentEmailDomainKey = "SOLPRAIA_AGENT_EMAIL_DOMAIN"
	OTPLogPathKey      = "SOLPRAIA_OTP_LOG_PATH"
	RampSpreadKey             = "SOLPRAIA_RAMP_SPREAD"
	RegisterCollisionRateKey  = "SOLPRAIA_REGISTER_COLLISION_RATE"
	RunLogPathKey              = "SOLPRAIA_RUN_LOG_PATH"
	SimulatorDatabaseURLKey    = "SOLPRAIA_SIMULATOR_DATABASE_URL"
	DatabaseURLKey             = "SOLPRAIA_DATABASE_URL"
	RustRootKey                = "SOLPRAIA_RUST_ROOT"
	ResetSimulatorDBKey        = "SOLPRAIA_RESET_SIMULATOR_DB"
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
	DefaultHTTPTimeout     = 30 * time.Second
	DefaultAgentPassword   = "45rtfgvb"
	DefaultAgentEmailDomain = "solpraia.com.br"
	DefaultRampSpread             = 3 * time.Second
	DefaultRegisterCollisionRate  = 0.15
	DefaultRunLogPath             = "logs/solpraia-load.log"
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

// AgentPassword is the shared password for adminN load accounts.
func AgentPassword() string {
	return envOr(AgentPasswordKey, DefaultAgentPassword)
}

// AgentEmailDomain is the domain part of adminN@domain emails.
func AgentEmailDomain() string {
	return envOr(AgentEmailDomainKey, DefaultAgentEmailDomain)
}

// OTPLogPath is the dev log file tail for mail/SMS OTP codes.
func OTPLogPath() string {
	return strings.TrimSpace(os.Getenv(OTPLogPathKey))
}

// RunLogPath is the fixed path for the full run transcript (truncated each start).
func RunLogPath() string {
	return envOr(RunLogPathKey, DefaultRunLogPath)
}

// SimulatorDatabaseURL is the PostgreSQL URL for solpraia_rust_simulator.
func SimulatorDatabaseURL() string {
	return strings.TrimSpace(os.Getenv(SimulatorDatabaseURLKey))
}

// DatabaseURL is the main solpraia_rust URL (for cargo child env). Derived from the simulator URL when unset.
func DatabaseURL() string {
	return strings.TrimSpace(os.Getenv(DatabaseURLKey))
}

// RustProjectRoot is the path to the solpraia-rust checkout (migrate/seed subprocess).
func RustProjectRoot() string {
	return strings.TrimSpace(os.Getenv(RustRootKey))
}

// ResetSimulatorOnStart defaults true; set SOLPRAIA_RESET_SIMULATOR_DB=false to skip.
func ResetSimulatorOnStart() bool {
	raw := strings.TrimSpace(os.Getenv(ResetSimulatorDBKey))
	if raw == "" {
		return true
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		return true
	}
	return v
}

// RampSpread is the max StartDelay spread per agent at boot.
func RampSpread() time.Duration {
	return envDuration(RampSpreadKey, DefaultRampSpread)
}

// RegisterCollisionRate is the probability [0,1] of sending another agent's e-mail or phone on register.
func RegisterCollisionRate() float64 {
	raw := os.Getenv(RegisterCollisionRateKey)
	if raw == "" {
		return DefaultRegisterCollisionRate
	}
	f, err := strconv.ParseFloat(raw, 64)
	if err != nil || f < 0 {
		return DefaultRegisterCollisionRate
	}
	if f > 1 {
		return 1
	}
	return f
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