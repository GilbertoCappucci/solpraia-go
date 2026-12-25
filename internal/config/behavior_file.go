package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

const (
	BehaviorConfigKey     = "SOLPRAIA_BEHAVIOR_CONFIG"
	DefaultBehaviorConfig = "config/behavior.json"
)

// BehaviorConfigPath returns SOLPRAIA_BEHAVIOR_CONFIG or the default behavior JSON path.
func BehaviorConfigPath() string {
	return envOr(BehaviorConfigKey, DefaultBehaviorConfig)
}

var behaviorDoc behaviorDocument
var behaviorLoaded bool

type behaviorDocument struct {
	Landing  landingBehavior  `json:"landing"`
	Timing   timingBehavior   `json:"timing"`
	Stay     stayBehavior     `json:"stay"`
	Register registerBehavior `json:"register"`
	Login    loginBehavior    `json:"login"`
}

// timingBehavior pauses between steps (human reading / typing).
type timingBehavior struct {
	StepMin        string `json:"step_min"`
	StepMax        string `json:"step_max"`
	FormMin        string `json:"form_min"`
	FormMax        string `json:"form_max"`
	SessionGapMin  string `json:"session_gap_min"`
	SessionGapMax  string `json:"session_gap_max"`
}

type landingBehavior struct {
	ThinkMin string             `json:"think_min"`
	ThinkMax string             `json:"think_max"`
	Edges    landingEdgeWeights `json:"edges"`
}

type landingEdgeWeights struct {
	Bounce   float64 `json:"bounce"`
	Stay     float64 `json:"stay"`
	Register float64 `json:"register"`
	Login    float64 `json:"login"`
}

type stayBehavior struct {
	Rounds int `json:"rounds"`
}

type registerBehavior struct {
	CollisionFirst float64 `json:"collision_first"`
	// Verification: full (default), email, phone (stop after verifyPhone), skip (stop at register 201).
	Verification string `json:"verification"`
}

type loginBehavior struct {
	WrongPassword float64 `json:"wrong_password"`
	// AfterSuccess: stop (default), gates (ContinueFromRedirect), me (gates + getAuthMe).
	AfterSuccess string `json:"after_success"`
}

// LoadBehaviorFile reads journey weights (missing file → built-in defaults).
func LoadBehaviorFile(path string) error {
	if path == "" {
		path = envOr(BehaviorConfigKey, DefaultBehaviorConfig)
	}
	path = strings.TrimSpace(path)
	if path == "" {
		return nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			behaviorDoc = defaultBehaviorDocument()
			behaviorLoaded = true
			return nil
		}
		return err
	}

	var doc behaviorDocument
	if err := json.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("behavior config %q: %w", path, err)
	}
	behaviorDoc = doc
	behaviorLoaded = true
	return nil
}

func defaultBehaviorDocument() behaviorDocument {
	return behaviorDocument{
		Landing: landingBehavior{
			ThinkMin: "8s",
			ThinkMax: "22s",
			Edges: landingEdgeWeights{
				Bounce:   0.35,
				Stay:     0.20,
				Register: 0.25,
				Login:    0.20,
			},
		},
		Timing: timingBehavior{
			StepMin:       "3s",
			StepMax:       "10s",
			FormMin:       "12s",
			FormMax:       "35s",
			SessionGapMin: "8s",
			SessionGapMax: "25s",
		},
		Stay: stayBehavior{Rounds: 3},
		Register: registerBehavior{
			CollisionFirst: 0.30,
		},
		Login: loginBehavior{
			WrongPassword: 0.25,
		},
	}
}

// Behavior returns loaded journey settings.
func Behavior() behaviorDocument {
	if !behaviorLoaded {
		_ = LoadBehaviorFile("")
	}
	return behaviorDoc
}

// BehaviorSingleSession is true when exactly one landing branch has weight > 0
// (e.g. behavior-register-only.json). The guest VU runs one journey and stops
// even if the global test duration has not elapsed.
// RegisterVerificationMode returns full, email, or skip for the register branch.
func RegisterVerificationMode() string {
	if !behaviorLoaded {
		_ = LoadBehaviorFile("")
	}
	switch strings.ToLower(strings.TrimSpace(behaviorDoc.Register.Verification)) {
	case "skip", "email", "phone":
		return strings.ToLower(strings.TrimSpace(behaviorDoc.Register.Verification))
	default:
		return "full"
	}
}

// LoginAfterSuccess returns stop, gates, or me after a successful loginWithPassword.
func LoginAfterSuccess() string {
	if !behaviorLoaded {
		_ = LoadBehaviorFile("")
	}
	switch strings.ToLower(strings.TrimSpace(behaviorDoc.Login.AfterSuccess)) {
	case "gates", "me":
		return strings.ToLower(strings.TrimSpace(behaviorDoc.Login.AfterSuccess))
	default:
		return "stop"
	}
}

func BehaviorSingleSession() bool {
	e := Behavior().Landing.Edges
	n := 0
	if e.Bounce > 0 {
		n++
	}
	if e.Stay > 0 {
		n++
	}
	if e.Register > 0 {
		n++
	}
	if e.Login > 0 {
		n++
	}
	return n == 1
}

// TimingBounds returns configured pause ranges for journey steps.
func TimingBounds() (stepMin, stepMax, formMin, formMax, sessMin, sessMax time.Duration) {
	t := Behavior().Timing
	stepMin, stepMax = 3*time.Second, 10*time.Second
	formMin, formMax = 12*time.Second, 35*time.Second
	sessMin, sessMax = 8*time.Second, 25*time.Second
	if d, ok := parseDur(t.StepMin); ok {
		stepMin = d
	}
	if d, ok := parseDur(t.StepMax); ok {
		stepMax = d
	}
	if d, ok := parseDur(t.FormMin); ok {
		formMin = d
	}
	if d, ok := parseDur(t.FormMax); ok {
		formMax = d
	}
	if d, ok := parseDur(t.SessionGapMin); ok {
		sessMin = d
	}
	if d, ok := parseDur(t.SessionGapMax); ok {
		sessMax = d
	}
	if stepMax < stepMin {
		stepMax = stepMin
	}
	if formMax < formMin {
		formMax = formMin
	}
	if sessMax < sessMin {
		sessMax = sessMin
	}
	return stepMin, stepMax, formMin, formMax, sessMin, sessMax
}

// LandingThink returns think bounds after loading landing.
func LandingThink() (min, max time.Duration) {
	b := Behavior().Landing
	min, max = 8*time.Second, 22*time.Second
	if d, ok := parseDur(b.ThinkMin); ok {
		min = d
	}
	if d, ok := parseDur(b.ThinkMax); ok {
		max = d
	}
	if max < min {
		max = min
	}
	return min, max
}

func parseDur(s string) (time.Duration, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return 0, false
	}
	return d, true
}