package main

import "strings"

// parseTestArgs aceita operationId antes ou depois das flags (flag padrão do Go só lê flags antes do primeiro arg não-flag).
func parseTestArgs(args []string) (operationID string, flagArgs []string) {
	if len(args) == 0 {
		return "", nil
	}
	if !strings.HasPrefix(args[0], "-") {
		return args[0], args[1:]
	}
	for i := 0; i < len(args); i++ {
		if strings.HasPrefix(args[i], "-") {
			continue
		}
		prevIsFlag := i > 0 && strings.HasPrefix(args[i-1], "-")
		if !prevIsFlag {
			return args[i], append(args[:i], args[i+1:]...)
		}
	}
	return "", args
}
