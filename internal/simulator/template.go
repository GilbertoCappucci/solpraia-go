package simulator

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Template carregado de catalog/simulator/human-template.json.
type Template struct {
	Version          int    `json:"version"`
	Description      string `json:"description,omitempty"`
	Meta struct {
		IDPrefix    string `json:"id_prefix"`
		EmailDomain string `json:"email_domain"`
	} `json:"meta"`
	Identity struct {
		Mode    string `json:"mode"` // indexed | random
		Indexed struct {
			EmailDomain string `json:"email_domain"`
			DefaultRole string `json:"default_role"`
			EmailPrefix string `json:"email_prefix,omitempty"`
			NamePrefix  string `json:"name_prefix,omitempty"`
		} `json:"indexed"`
		Random struct {
			EmailDomain string `json:"email_domain"`
		} `json:"random"`
	} `json:"identity"`
	Personality struct {
		DefaultRole  string  `json:"default_role"`
		PaceMin      float64 `json:"pace_min"`
		PaceMax      float64 `json:"pace_max"`
		StartDelayMS struct {
			Min int `json:"min"`
			Max int `json:"max"`
		} `json:"start_delay_ms"`
	} `json:"personality"`
	Random struct {
		PasswordLength int    `json:"password_length"`
		PhoneDDDPool   string `json:"phone_ddd_pool"`
		NamePool       string `json:"name_pool"`
		LocalePool     string `json:"locale_pool"`
		DevicePool     string `json:"device_pool"`
	} `json:"random"`
	AuthPathWeights map[string]float64 `json:"auth_path_weights"`
	Client          struct {
		AuthModeWeights      map[string]float64 `json:"auth_mode_weights"`
		RememberLoginWeights map[string]float64 `json:"remember_login_weights"`
	} `json:"client"`
	Behavior struct {
		AuthThinkDelayMS struct {
			Min int `json:"min"`
			Max int `json:"max"`
		} `json:"auth_think_delay_ms"`
		ThinkDelayMS struct {
			Min int `json:"min"`
			Max int `json:"max"`
		} `json:"think_delay_ms"`
		FunnelStepThinkMS struct {
			Min int `json:"min"`
			Max int `json:"max"`
		} `json:"funnel_step_think_ms"`
		OTPRetryMax           int `json:"otp_retry_max"`
		ResendCooldownRespect bool `json:"resend_cooldown_respect"`
		ResendCooldownSeconds struct {
			Email int `json:"email"`
			Phone int `json:"phone"`
		} `json:"resend_cooldown_seconds"`
	} `json:"behavior"`
}

// Pools listas para randomização (catalog/simulator/pools.json).
type Pools struct {
	Version            int      `json:"version"`
	OwnerDisplayNames  []string `json:"owner_display_names"`
	GivenNames         []string `json:"given_names"`
	FamilyNames        []string `json:"family_names"`
	Nicknames          []string `json:"nicknames"`
	BrazilMobileDDD    []string `json:"brazil_mobile_ddd"`
	UILocales          []string `json:"ui_locales"`
	DeviceNames        []string `json:"device_names"`
	PlanIntents        []string `json:"plan_intents"`
	PaymentMethodIntents []string `json:"payment_method_intents"`
	ScenarioGoals      []string `json:"scenario_goals"`
	ScenarioStopAfter  []string `json:"scenario_stop_after"`
}

// Catalog agrupa template + pools.
type Catalog struct {
	Template Template
	Pools    Pools
}

func LoadCatalog(templatePath, poolsPath string) (*Catalog, error) {
	tpl, err := loadTemplate(templatePath)
	if err != nil {
		return nil, err
	}
	pools, err := loadPools(poolsPath)
	if err != nil {
		return nil, err
	}
	return &Catalog{Template: *tpl, Pools: *pools}, nil
}

func loadTemplate(path string) (*Template, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("template: %w", err)
	}
	var t Template
	if err := json.Unmarshal(data, &t); err != nil {
		return nil, fmt.Errorf("template parse: %w", err)
	}
	if t.Meta.EmailDomain == "" {
		t.Meta.EmailDomain = "sim.solpraia.test"
	}
	if t.Meta.IDPrefix == "" {
		t.Meta.IDPrefix = "sim"
	}
	if t.Random.PasswordLength < 8 {
		t.Random.PasswordLength = 12
	}
	mode := strings.TrimSpace(t.Identity.Mode)
	if mode == "" {
		t.Identity.Mode = "indexed"
	}
	if t.Personality.PaceMin <= 0 {
		t.Personality.PaceMin = 0.85
	}
	if t.Personality.PaceMax < t.Personality.PaceMin {
		t.Personality.PaceMax = t.Personality.PaceMin
	}
	if t.Behavior.OTPRetryMax < 1 {
		t.Behavior.OTPRetryMax = 3
	}
	if t.Behavior.ResendCooldownSeconds.Email <= 0 {
		t.Behavior.ResendCooldownSeconds.Email = 10
	}
	if t.Behavior.ResendCooldownSeconds.Phone <= 0 {
		t.Behavior.ResendCooldownSeconds.Phone = 10
	}
	return &t, nil
}

func loadPools(path string) (*Pools, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("pools: %w", err)
	}
	var p Pools
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("pools parse: %w", err)
	}
	return &p, nil
}