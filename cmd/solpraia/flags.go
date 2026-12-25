package main

import (
	"fmt"
	"strings"
)

// cliVars acumula -var chave=valor (pode repetir a flag).
type cliVars map[string]string

func (c *cliVars) String() string {
	return ""
}

func (c *cliVars) Set(s string) error {
	k, v, ok := strings.Cut(s, "=")
	if !ok {
		return fmt.Errorf("-var espera chave=valor, recebeu %q", s)
	}
	k = strings.TrimSpace(k)
	if k == "" {
		return fmt.Errorf("chave vazia em -var")
	}
	if *c == nil {
		*c = make(map[string]string)
	}
	(*c)[k] = v
	return nil
}

func buildSubstVars(email, password string, extra cliVars) map[string]string {
	vars := make(map[string]string)
	for k, v := range extra {
		vars[k] = v
	}
	if strings.TrimSpace(email) != "" {
		vars["EMAIL"] = email
	}
	if strings.TrimSpace(password) != "" {
		vars["PASSWORD"] = password
	}
	return vars
}
