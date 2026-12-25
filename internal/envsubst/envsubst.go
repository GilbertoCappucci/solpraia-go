package envsubst

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
)

var varRE = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)

// String substitui ${VAR} pelo valor de ambiente (vazio se ausente).
func String(s string) string {
	return varRE.ReplaceAllStringFunc(s, func(m string) string {
		name := varRE.FindStringSubmatch(m)[1]
		return os.Getenv(name)
	})
}

// JSON percorre strings em um documento JSON e aplica String.
func JSON(raw json.RawMessage) (json.RawMessage, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, err
	}
	walk(&v)
	out, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func walk(v *any) {
	switch x := (*v).(type) {
	case map[string]any:
		for k, val := range x {
			walk(&val)
			x[k] = val
		}
	case []any:
		for i, val := range x {
			walk(&val)
			x[i] = val
		}
	case string:
		*v = String(x)
	}
}

// MapStrings aplica String em cada valor.
func MapStrings(m map[string]string) map[string]string {
	if m == nil {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = String(v)
	}
	return out
}

// MissingEnvVars retorna nomes de variáveis referenciadas em s que estão vazias.
func MissingEnvVars(s string) []string {
	var missing []string
	for _, m := range varRE.FindAllStringSubmatch(s, -1) {
		name := m[1]
		if os.Getenv(name) == "" {
			missing = append(missing, name)
		}
	}
	return unique(missing)
}

func unique(ss []string) []string {
	seen := make(map[string]struct{}, len(ss))
	var out []string
	for _, s := range ss {
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

// RawContainsEmptyAfterSubst retorna true se algum campo string ficaria vazio após substituição.
func RawContainsEmptyAfterSubst(raw json.RawMessage) bool {
	s := string(raw)
	if !strings.Contains(s, "${") {
		return false
	}
	sub := String(s)
	return strings.Contains(sub, `""`) || strings.Contains(sub, ": null")
}
