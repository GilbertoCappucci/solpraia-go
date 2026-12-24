package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/solpraia/solpraia-go/internal/agent"
)

const (
	AgentsConfigKey     = "SOLPRAIA_AGENTS_CONFIG"
	DefaultAgentsConfig = "config/agents.json"
)

// agentsFile holds parsed config/agents.json (optional).
var agentsFile agentsDocument

// agentsLoaded is true when agents.json was read successfully.
var agentsLoaded bool

type agentsDocument struct {
	Role        string             `json:"role"`
	Identity    agentsIdentity     `json:"identity"`
	Personality agentsPersonality  `json:"personality"`
	Register    agentsRegister     `json:"register"`
}

type agentsIdentity struct {
	EmailDomain string `json:"email_domain"`
	Password    string `json:"password"`
	EmailPrefix string `json:"email_prefix"`
	NamePrefix  string `json:"name_prefix"`
}

type agentsPersonality struct {
	ThinkMin   string  `json:"think_min"`
	ThinkMax   string  `json:"think_max"`
	RampSpread string  `json:"ramp_spread"`
	PaceMin    float64 `json:"pace_min"`
	PaceMax    float64 `json:"pace_max"`
}

type agentsRegister struct {
	CollisionRate float64 `json:"collision_rate"`
	MaxAttempts   int     `json:"max_attempts"`
}

// LoadAgentsFile reads agent behavior config (missing file is not an error).
func LoadAgentsFile(path string) error {
	if path == "" {
		path = envOr(AgentsConfigKey, DefaultAgentsConfig)
	}
	path = strings.TrimSpace(path)
	if path == "" {
		return nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	var doc agentsDocument
	if err := json.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("agents config %q: %w", path, err)
	}

	agentsFile = doc
	agentsLoaded = true
	return nil
}

// AgentDefaults builds SpawnPersonalities knobs (env overrides file overrides code).
func AgentDefaults(thinkMin, thinkMax, ramp time.Duration) agent.Defaults {
	def := agent.DefaultStaffForAuth(agent.ThinkProfile{Min: thinkMin, Max: thinkMax}, ramp)
	if !agentsLoaded {
		return def
	}

	if role := parseRole(agentsFile.Role); role != "" {
		def.Role = role
	}
	if agentsFile.Personality.PaceMin > 0 {
		def.PaceMin = agentsFile.Personality.PaceMin
	}
	if agentsFile.Personality.PaceMax >= def.PaceMin {
		def.PaceMax = agentsFile.Personality.PaceMax
	}

	return def
}

// AgentIdentityConfig merges file + env for adminN accounts.
func AgentIdentityConfig() agent.IdentityConfig {
	cfg := agent.IdentityConfig{
		EmailDomain: DefaultAgentEmailDomain,
		Password:    DefaultAgentPassword,
	}
	if agentsLoaded {
		if agentsFile.Identity.EmailDomain != "" {
			cfg.EmailDomain = agentsFile.Identity.EmailDomain
		}
		if agentsFile.Identity.Password != "" {
			cfg.Password = agentsFile.Identity.Password
		}
		if agentsFile.Identity.EmailPrefix != "" {
			cfg.EmailPrefix = agentsFile.Identity.EmailPrefix
		}
		if agentsFile.Identity.NamePrefix != "" {
			cfg.NamePrefix = agentsFile.Identity.NamePrefix
		}
	}
	if v := os.Getenv(AgentPasswordKey); v != "" {
		cfg.Password = v
	}
	if v := os.Getenv(AgentEmailDomainKey); v != "" {
		cfg.EmailDomain = v
	}
	cfg.ApplyRoleDefaults(AgentRole())
	return cfg
}

// ThinkMinFromSources applies agents.json when env not set.
func ThinkMinFromSources() time.Duration {
	if os.Getenv(ThinkMinKey) != "" {
		return ThinkMin()
	}
	if agentsLoaded {
		if d, ok := parseDurationField(agentsFile.Personality.ThinkMin); ok {
			return d
		}
	}
	return DefaultThinkMin
}

// ThinkMaxFromSources applies agents.json when env not set.
func ThinkMaxFromSources() time.Duration {
	if os.Getenv(ThinkMaxKey) != "" {
		return ThinkMax()
	}
	if agentsLoaded {
		if d, ok := parseDurationField(agentsFile.Personality.ThinkMax); ok {
			return d
		}
	}
	return DefaultThinkMax
}

// RampSpreadFromSources applies agents.json when env not set.
func RampSpreadFromSources() time.Duration {
	if os.Getenv(RampSpreadKey) != "" {
		return RampSpread()
	}
	if agentsLoaded {
		if d, ok := parseDurationField(agentsFile.Personality.RampSpread); ok {
			return d
		}
	}
	return DefaultRampSpread
}

// RegisterCollisionRateFromSources merges env and file.
func RegisterCollisionRateFromSources() float64 {
	if os.Getenv(RegisterCollisionRateKey) != "" {
		return RegisterCollisionRate()
	}
	if agentsLoaded && agentsFile.Register.CollisionRate >= 0 {
		return clamp01(agentsFile.Register.CollisionRate)
	}
	return DefaultRegisterCollisionRate
}

// RegisterMaxAttempts returns bootstrap retry limit.
func RegisterMaxAttempts() int {
	if agentsLoaded && agentsFile.Register.MaxAttempts > 0 {
		return agentsFile.Register.MaxAttempts
	}
	return 12
}

func parseRole(raw string) agent.Role {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "admin":
		return agent.RoleAdmin
	case "staff":
		return agent.RoleStaff
	case "customer":
		return agent.RoleCustomer
	case "guest":
		return agent.RoleGuest
	case "anonymous": // legado → guest (não logado)
		return agent.RoleGuest
	default:
		return ""
	}
}

// AgentRole returns the configured role or admin when auth scenarios expect owners.
func AgentRole() agent.Role {
	if agentsLoaded {
		if role := parseRole(agentsFile.Role); role != "" {
			return role
		}
	}
	return agent.RoleAdmin
}

func parseDurationField(raw string) (time.Duration, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, false
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, false
	}
	return d, true
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}