package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/GilbertoCappucci/solpraia-go/internal/catalog"
)

// loadJSONInput aceita JSON inline ou @caminho/para/arquivo.json
func loadJSONInput(s string) (json.RawMessage, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	var data []byte
	if strings.HasPrefix(s, "@") {
		path := strings.TrimSpace(strings.TrimPrefix(s, "@"))
		if path == "" {
			return nil, fmt.Errorf("caminho vazio após @")
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("ler JSON %s: %w", path, err)
		}
		data = raw
	} else {
		data = []byte(s)
	}
	if !json.Valid(data) {
		return nil, fmt.Errorf("JSON inválido")
	}
	return json.RawMessage(data), nil
}

func mergeUsage(base catalog.UsageOperation, overlay catalog.UsageOperation) catalog.UsageOperation {
	out := base
	if overlay.ExpectStatus != 0 {
		out.ExpectStatus = overlay.ExpectStatus
	}
	if overlay.Path != nil {
		out.Path = overlay.Path
	}
	if overlay.Query != nil {
		out.Query = overlay.Query
	}
	if overlay.Headers != nil {
		out.Headers = overlay.Headers
	}
	if len(overlay.Body) > 0 {
		out.Body = overlay.Body
	}
	if overlay.BearerToken != "" {
		out.BearerToken = overlay.BearerToken
	}
	if overlay.Note != "" {
		out.Note = overlay.Note
	}
	return out
}
