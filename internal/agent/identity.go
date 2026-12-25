package agent

import (
	"fmt"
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
	digits := phoneNationalDigits(index)
	return Identity{
		Index: index,
		Name:  fmt.Sprintf("%s%d", namePrefix, index),
		Email: fmt.Sprintf("%s%d@%s", emailPrefix, index, domain),
		Phone: formatBrazilMobile(digits),
	}
}

// phoneNationalDigits returns an 11-digit BR mobile (DDD 11 + 9 + 8-digit suffix) unique per agent.
// E.164 is always +55 + these 11 digits (13 digits total), within ITU-T limits and Rust MobilePhone rule.
func phoneNationalDigits(index int) string {
	if index < 1 {
		index = 1
	}
	const maxIndex = 99_999_999
	if index > maxIndex {
		index = ((index-1)%maxIndex + 1)
	}
	return fmt.Sprintf("119%08d", index)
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