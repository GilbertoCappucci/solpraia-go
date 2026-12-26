package config

import (
	"bufio"
	"os"
	"strings"
)

// LoadDotEnv define variáveis ausentes a partir de um arquivo estilo .env (sem sobrescrever o ambiente).
func LoadDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		v = strings.Trim(v, `"'`)
		if k == "" {
			continue
		}
		if os.Getenv(k) == "" {
			_ = os.Setenv(k, v)
		}
	}
	return sc.Err()
}

// BaseURL lê SOLPRAIA_BASE_URL com fallback local.
func BaseURL() string {
	if v := strings.TrimSpace(os.Getenv("SOLPRAIA_BASE_URL")); v != "" {
		return strings.TrimRight(v, "/")
	}
	return "http://127.0.0.1:8002"
}

// BearerToken lê SOLPRAIA_BEARER_TOKEN.
func BearerToken() string {
	return strings.TrimSpace(os.Getenv("SOLPRAIA_BEARER_TOKEN"))
}

// SimPassword senha compartilhada dos agentes indexed (paridade adminN / seed Rust).
func SimPassword() string {
	return strings.TrimSpace(os.Getenv("SOLPRAIA_SIM_PASSWORD"))
}
