package funnel

import (
	"encoding/json"
	"fmt"
	"os"
)

// Catalog mapeia next_action (orchestrator) → operationIds sugeridos (sem regra de negócio).
type Catalog struct {
	Version             int                    `json:"version"`
	BootstrapOperation  string                 `json:"bootstrap_operation"`
	Note                string                 `json:"note,omitempty"`
	NextAction          map[string]Step        `json:"next_action"`
}

// Step orienta cliente/simulador após resolveAuthBootstrap.
type Step struct {
	Summary    string        `json:"summary"`
	Terminal   bool          `json:"terminal,omitempty"`
	AutoRun    string        `json:"auto_run,omitempty"`
	Operations []OperationRef `json:"operations"`
}

// OperationRef aponta para operationId do docs/api/catalog.md.
type OperationRef struct {
	ID   string `json:"id"`
	Note string `json:"note,omitempty"`
}

func LoadCatalog(path string) (*Catalog, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("abrir funnel: %w", err)
	}
	var c Catalog
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("parse funnel: %w", err)
	}
	if c.BootstrapOperation == "" {
		c.BootstrapOperation = "resolveAuthBootstrap"
	}
	if len(c.NextAction) == 0 {
		return nil, fmt.Errorf("funnel %s sem next_action", path)
	}
	return &c, nil
}

// StepFor devolve o passo cliente para um next_action do backend.
func (c *Catalog) StepFor(nextAction string) (Step, bool) {
	s, ok := c.NextAction[nextAction]
	return s, ok
}