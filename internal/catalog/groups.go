package catalog

import (
	"encoding/json"
	"fmt"
	"os"
)

// GroupsCatalog agrupa operationIds para modos grupo e todos (futuro).
type GroupsCatalog struct {
	Version int          `json:"version"`
	Groups  []GroupEntry `json:"groups"`
}

type GroupEntry struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Operations []string `json:"operations"`
}

func LoadGroups(path string) (*GroupsCatalog, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("abrir grupos: %w", err)
	}
	var g GroupsCatalog
	if err := json.Unmarshal(data, &g); err != nil {
		return nil, fmt.Errorf("parse grupos: %w", err)
	}
	return &g, nil
}
