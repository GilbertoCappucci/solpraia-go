package agent

import (
	"fmt"
	"strconv"
	"strings"
)

// Identity is one synthetic owner account (admin1, admin2, …).
type Identity struct {
	Index int
	Name  string
	Email string
	Phone string
}

// IdentityConfig builds admin identities for load runs.
type IdentityConfig struct {
	EmailDomain string
	Password    string
	EmailPrefix string
	NamePrefix  string
}

// NewIdentity returns the n-th load agent (1-based index).
func NewIdentity(index int, cfg IdentityConfig) Identity {
	if index < 1 {
		index = 1
	}
	domain := strings.TrimSpace(cfg.EmailDomain)
	if domain == "" {
		domain = "solpraia.com.br"
	}
	emailPrefix := strings.TrimSpace(cfg.EmailPrefix)
	if emailPrefix == "" {
		emailPrefix = "admin"
	}
	namePrefix := strings.TrimSpace(cfg.NamePrefix)
	if namePrefix == "" {
		namePrefix = "Admin"
	}
	digits := phoneDigits(index)
	return Identity{
		Index: index,
		Name:  fmt.Sprintf("%s%d", namePrefix, index),
		Email: fmt.Sprintf("%s%d@%s", emailPrefix, index, domain),
		Phone: formatBrazilMobile(digits),
	}
}

// phoneDigits implements the admin phone series documented in docs/agent-personalities.md.
func phoneDigits(index int) string {
	const firstBase = "11123456789"
	const secondBase = "223456781"

	if index < 1 {
		index = 1
	}
	if index == 1 {
		return firstBase
	}
	if index <= 99 {
		s := firstBase
		for i := 2; i <= index; i++ {
			s += strconv.Itoa((i - 1) % 10)
		}
		return s
	}

	offset := index - 99
	if offset == 1 {
		return secondBase
	}
	s := secondBase
	for i := 2; i <= offset; i++ {
		s += strconv.Itoa((i - 1) % 10)
	}
	return s
}

// formatBrazilMobile turns digit runs into a register-friendly BR mobile (+55 DDD 9…).
func formatBrazilMobile(digits string) string {
	digits = strings.TrimSpace(digits)
	if digits == "" {
		return "+5511987654321"
	}
	if strings.HasPrefix(digits, "+") {
		return digits
	}
	return "+55" + digits
}