package catalog

import (
	"encoding/json"
	"fmt"
	"os"
)

// UsageCatalog parâmetros e expectativas por operationId (editável; não vem do solpraia-rust).
type UsageCatalog struct {
	Version    int                       `json:"version"`
	Operations map[string]UsageOperation `json:"operations"`
}

// UsageOperation request de teste e status esperado.
type UsageOperation struct {
	ExpectStatus int               `json:"expect_status"`
	Path         map[string]string `json:"path,omitempty"`
	Query        map[string]string `json:"query,omitempty"`
	Headers      map[string]string `json:"headers,omitempty"`
	Body         json.RawMessage   `json:"body,omitempty"`
	BearerToken  string            `json:"bearer_token,omitempty"`
	Skip         bool              `json:"skip,omitempty"`
	Note         string            `json:"note,omitempty"`
}

func LoadUsage(path string) (*UsageCatalog, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("abrir catálogo de uso: %w", err)
	}
	var u UsageCatalog
	if err := json.Unmarshal(data, &u); err != nil {
		return nil, fmt.Errorf("parse catálogo de uso: %w", err)
	}
	if u.Operations == nil {
		u.Operations = make(map[string]UsageOperation)
	}
	return &u, nil
}

func (u *UsageCatalog) Get(operationID string) (UsageOperation, bool) {
	op, ok := u.Operations[operationID]
	return op, ok
}
