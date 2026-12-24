package scenario

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/solpraia/solpraia-go/internal/client"
)

// Step is one HTTP call in a scenario.
type Step struct {
	OperationID string `json:"operationId,omitempty" yaml:"operationId,omitempty"`
	Method      string `json:"method" yaml:"method"`
	Path        string `json:"path" yaml:"path"`
	ExpectStatus int   `json:"expectStatus" yaml:"expectStatus"`
}

// Kind selects the executor (http steps vs auth flows).
type Kind string

const (
	KindHTTP        Kind = "http"
	KindAuthSession Kind = "auth_session"
	KindAuthBearer   Kind = "auth_bearer"
	KindJourneyGuest Kind = "journey_guest"
)

// Definition is a named load script.
type Definition struct {
	Name  string `json:"name" yaml:"name"`
	Kind  Kind   `json:"kind" yaml:"kind"`
	Steps []Step `json:"steps" yaml:"steps"`
}

// RunError describes a failed step (contract or transport).
type RunError struct {
	Step   Step
	Detail string
}

func (e RunError) Error() string {
	op := e.Step.OperationID
	if op == "" {
		op = e.Step.Method + " " + e.Step.Path
	}
	return fmt.Sprintf("%s: %s", op, e.Detail)
}

// Smoke is the built-in getApiVersion check.
func Smoke() Definition {
	return Definition{
		Name: "smoke",
		Kind: KindHTTP,
		Steps: []Step{
			{
				OperationID:  "getApiVersion",
				Method:       "GET",
				Path:         "/api/v1/version",
				ExpectStatus: 200,
			},
		},
	}
}

// Load reads a JSON scenario file (YAML can be added later; smoke uses builtin or scenarios/smoke.json).
func Load(path string) (Definition, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Definition{}, err
	}

	var def Definition
	if err := json.Unmarshal(data, &def); err != nil {
		return Definition{}, fmt.Errorf("parse scenario %q: %w", path, err)
	}
	if def.Kind == "" {
		def.Kind = KindHTTP
	}
	if def.Kind == KindHTTP && len(def.Steps) == 0 {
		return Definition{}, fmt.Errorf("scenario %q has no steps", path)
	}
	normalize(&def)
	return def, nil
}

// Resolve returns a scenario by builtin name or file path.
func AuthSession() Definition {
	return Definition{Name: "auth_session", Kind: KindAuthSession}
}

func AuthBearer() Definition {
	return Definition{Name: "auth_bearer", Kind: KindAuthBearer}
}

func JourneyGuest() Definition {
	return Definition{Name: "journey_guest", Kind: KindJourneyGuest}
}

func Resolve(nameOrPath string) (Definition, error) {
	nameOrPath = strings.TrimSpace(nameOrPath)
	switch strings.ToLower(nameOrPath) {
	case "", "smoke":
		return Smoke(), nil
	case "auth_session", "auth-session":
		return AuthSession(), nil
	case "auth_bearer", "auth-bearer":
		return AuthBearer(), nil
	case "journey_guest", "journey-guest":
		return JourneyGuest(), nil
	default:
		if strings.HasSuffix(nameOrPath, ".json") || strings.Contains(nameOrPath, "/") {
			return Load(nameOrPath)
		}
		return Definition{}, fmt.Errorf("unknown builtin scenario %q (use smoke or a .json path)", nameOrPath)
	}
}

func normalize(def *Definition) {
	for i := range def.Steps {
		def.Steps[i].Method = strings.ToUpper(strings.TrimSpace(def.Steps[i].Method))
		if def.Steps[i].ExpectStatus == 0 {
			def.Steps[i].ExpectStatus = 200
		}
	}
}

// RunOnce executes all steps once; returns per-step latency and optional error.
func RunOnce(c *client.Client, def Definition) ([]time.Duration, error) {
	normalize(&def)

	var latencies []time.Duration
	for _, step := range def.Steps {
		res, err := c.Do(step.Method, step.Path, nil)
		latencies = append(latencies, res.Latency)

		if err != nil {
			return latencies, RunError{Step: step, Detail: err.Error()}
		}
		if res.StatusCode != step.ExpectStatus {
			return latencies, RunError{
				Step: step,
				Detail: fmt.Sprintf("status %d, want %d, body=%q", res.StatusCode, step.ExpectStatus, truncate(string(res.Body), 200)),
			}
		}
		if step.OperationID == "getApiVersion" {
			if err := validateGetAPIVersion(res.Body); err != nil {
				return latencies, RunError{Step: step, Detail: err.Error()}
			}
		}
	}

	return latencies, nil
}

func validateGetAPIVersion(body []byte) error {
	var payload struct {
		Laravel string `json:"laravel"`
		Product string `json:"product"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}
	if payload.Laravel == "" {
		return fmt.Errorf("missing laravel field")
	}
	if payload.Product != "solpraia-rust" {
		return fmt.Errorf("product=%q, want solpraia-rust", payload.Product)
	}
	return nil
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}