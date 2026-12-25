package envsubst

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
)

var varRE = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)

// Substitutor resolve ${VAR} a partir de Vars (CLI) e depois do ambiente.
type Substitutor struct {
	Vars map[string]string
}

func (s *Substitutor) resolve(name string) string {
	if s != nil && s.Vars != nil {
		if v, ok := s.Vars[name]; ok && v != "" {
			return v
		}
	}
	return os.Getenv(name)
}

// String substitui ${VAR} pelo valor resolvido.
func (s *Substitutor) String(str string) string {
	return varRE.ReplaceAllStringFunc(str, func(m string) string {
		name := varRE.FindStringSubmatch(m)[1]
		return s.resolve(name)
	})
}

// JSON percorre strings em um documento JSON e aplica String.
func (s *Substitutor) JSON(raw json.RawMessage) (json.RawMessage, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, err
	}
	s.walk(&v)
	out, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Substitutor) walk(v *any) {
	switch x := (*v).(type) {
	case map[string]any:
		for k, val := range x {
			s.walk(&val)
			x[k] = val
		}
	case []any:
		for i, val := range x {
			s.walk(&val)
			x[i] = val
		}
	case string:
		*v = s.String(x)
	}
}

// MapStrings aplica String em cada valor.
func (s *Substitutor) MapStrings(m map[string]string) map[string]string {
	if m == nil {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = s.String(v)
	}
	return out
}

// MissingVars retorna nomes referenciados em s que ficaram vazios após resolução.
func (s *Substitutor) MissingVars(template string) []string {
	var missing []string
	for _, m := range varRE.FindAllStringSubmatch(template, -1) {
		name := m[1]
		if strings.TrimSpace(s.resolve(name)) == "" {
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
