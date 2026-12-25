package catalog

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

var pathParamRE = regexp.MustCompile(`\{([a-zA-Z0-9_]+)\}`)

// PathPlaceholderNames lista nomes em `{token}` no path do contrato.
func PathPlaceholderNames(pathTemplate string) []string {
	matches := pathParamRE.FindAllStringSubmatch(pathTemplate, -1)
	if len(matches) == 0 {
		return nil
	}
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		out = append(out, m[1])
	}
	return out
}

// FormatMapJSON exemplo compacto de map path/query.
func FormatMapJSON(m map[string]string) string {
	if len(m) == 0 {
		return "—"
	}
	return compactJSON(m, 160)
}

// FormatBodyExemplo body de usage.json em uma linha.
func FormatBodyExemplo(raw json.RawMessage) string {
	if len(raw) == 0 {
		return "—"
	}
	return compactJSON(raw, 200)
}

func compactJSON(v any, maxLen int) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "—"
	}
	s := string(b)
	if maxLen > 0 && len(s) > maxLen {
		return s[:maxLen-1] + "…"
	}
	return s
}

// FormatPathParamExemplo valores em usage ou placeholders do contrato.
func FormatPathParamExemplo(pathTemplate string, usagePath map[string]string) string {
	if len(usagePath) > 0 {
		return FormatMapJSON(usagePath)
	}
	names := PathPlaceholderNames(pathTemplate)
	if len(names) == 0 {
		return "—"
	}
	parts := make([]string, len(names))
	for i, n := range names {
		parts[i] = fmt.Sprintf("%s={%s}", n, n)
	}
	return strings.Join(parts, ", ")
}

// ListRow colunas prontas para impressão.
type ListRow struct {
	OperationID  string
	Method       string
	Path         string
	PathExample  string
	QueryExample string
	BodyExample  string
	HasUsage     bool
}

// BuildListRow monta uma linha do comando list.
func BuildListRow(op Operation, usage UsageOperation, hasUsage bool) ListRow {
	pathEx := FormatPathParamExemplo(op.Path, usage.Path)
	queryEx := FormatMapJSON(usage.Query)
	bodyEx := FormatBodyExemplo(usage.Body)

	if !hasUsage {
		if len(PathPlaceholderNames(op.Path)) > 0 && pathEx == "—" {
			pathEx = FormatPathParamExemplo(op.Path, nil)
		}
		if needsBodyHint(op.Method) {
			bodyEx = "(defina em usage.json ou -body)"
		}
	}

	return ListRow{
		OperationID:  op.OperationID,
		Method:       op.Method,
		Path:         op.Path,
		PathExample:  pathEx,
		QueryExample: queryEx,
		BodyExample:  bodyEx,
		HasUsage:     hasUsage,
	}
}

func needsBodyHint(method string) bool {
	switch strings.ToUpper(method) {
	case "POST", "PUT", "PATCH":
		return true
	default:
		return false
	}
}
