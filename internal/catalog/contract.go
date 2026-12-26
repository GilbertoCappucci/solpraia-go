package catalog

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

var (
	indexRowRE  = regexp.MustCompile(`^\|\s*` + "`" + `([^` + "`" + `]+)` + "`" + `\s*\|\s*(\w+)\s*\|\s*` + "`" + `([^` + "`" + `]+)` + "`" + `\s*\|`)
	sectionRE   = regexp.MustCompile(`^###\s+` + "`" + `([^` + "`" + `]+)` + "`" + `\s+—`)
)

// Operation descreve uma linha do índice em docs/api/catalog.md (gerado pelo solpraia-rust).
type Operation struct {
	OperationID string
	Method      string
	Path        string
	AuthSummary string
	// RequestBodyKind: "" (desconhecido), "none" (sem corpo), "json" (corpo JSON documentado).
	RequestBodyKind string
}

// LoadContract lê o índice de operationId → método + path a partir do catalog.md.
func LoadContract(catalogPath string) (map[string]Operation, error) {
	f, err := os.Open(catalogPath)
	if err != nil {
		return nil, fmt.Errorf("abrir catálogo: %w", err)
	}
	defer f.Close()

	ops := make(map[string]Operation)
	inIndex := false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "## Índice") {
			inIndex = true
			continue
		}
		if !inIndex {
			continue
		}
		if strings.HasPrefix(line, "## ") && !strings.HasPrefix(line, "## Índice") {
			break
		}
		m := indexRowRE.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		id := strings.TrimSpace(m[1])
		if id == "operationId" {
			continue
		}
		parts := strings.Split(line, "|")
		auth := ""
		if len(parts) > 4 {
			auth = strings.TrimSpace(parts[4])
		}
		ops[id] = Operation{
			OperationID: id,
			Method:      strings.ToUpper(strings.TrimSpace(m[2])),
			Path:        strings.TrimSpace(m[3]),
			AuthSummary: auth,
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("ler catálogo: %w", err)
	}
	if len(ops) == 0 {
		return nil, fmt.Errorf("nenhuma operação encontrada em %s (sincronize docs/api/catalog.md do solpraia-rust)", catalogPath)
	}

	raw, err := os.ReadFile(catalogPath)
	if err != nil {
		return nil, fmt.Errorf("ler catálogo (corpo): %w", err)
	}
	enrichRequestBodyKinds(ops, string(raw))

	return ops, nil
}

func enrichRequestBodyKinds(ops map[string]Operation, content string) {
	var current string
	for _, line := range strings.Split(content, "\n") {
		if m := sectionRE.FindStringSubmatch(line); m != nil {
			current = strings.TrimSpace(m[1])
			continue
		}
		if current == "" {
			continue
		}
		if _, ok := ops[current]; !ok {
			continue
		}
		trimmed := strings.TrimSpace(line)
		if strings.Contains(trimmed, "**Request:** sem corpo JSON") {
			op := ops[current]
			op.RequestBodyKind = "none"
			ops[current] = op
		}
		if strings.HasPrefix(trimmed, "**Request (JSON)**") {
			op := ops[current]
			op.RequestBodyKind = "json"
			ops[current] = op
		}
	}
}

// RequiresJSONBody indica se o cliente deve enviar corpo JSON (catálogo + método).
func (o Operation) RequiresJSONBody() bool {
	switch o.Method {
	case "POST", "PUT", "PATCH":
	default:
		return false
	}
	if o.RequestBodyKind == "none" {
		return false
	}
	return true
}

// NeedsAuth indica se o índice exige autenticação (Bearer e/ou cookie de sessão).
func (o Operation) NeedsAuth() bool {
	s := strings.ToLower(o.AuthSummary)
	if strings.Contains(s, "nenhuma") {
		return false
	}
	return strings.Contains(s, "bearer") || strings.Contains(s, "sessão") || strings.Contains(s, "cookie")
}

// AllowsSessionCookie é true quando o catálogo aceita sessão HTTP (cookie jar após login).
func (o Operation) AllowsSessionCookie() bool {
	s := strings.ToLower(o.AuthSummary)
	return strings.Contains(s, "sessão") || strings.Contains(s, "cookie")
}

// NeedsBearer mantém nome legado — preferir NeedsAuth.
func (o Operation) NeedsBearer() bool {
	return o.NeedsAuth()
}
