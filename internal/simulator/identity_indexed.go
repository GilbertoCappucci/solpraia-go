package simulator

import (
	"fmt"
	"math/rand"
	"strings"
)

// IndexedIdentityConfig séries adminN/staffN (telefone BR válido por índice).
type IndexedIdentityConfig struct {
	EmailDomain  string
	EmailPrefix  string
	NamePrefix   string
	Password     string
	PasswordLen  int
}

// BuildIndexed monta identidade + contato + credenciais só a partir do índice (1-based).
func BuildIndexed(index int, role Role, cfg IndexedIdentityConfig) (Identity, Contact, Credentials, error) {
	if index < 1 {
		index = 1
	}
	domain := strings.TrimSpace(cfg.EmailDomain)
	if domain == "" {
		domain = "solpraia.com.br"
	}
	emailP, nameP := role.emailNamePrefix()
	if strings.TrimSpace(cfg.EmailPrefix) != "" {
		emailP = strings.TrimSpace(cfg.EmailPrefix)
	}
	if strings.TrimSpace(cfg.NamePrefix) != "" {
		nameP = strings.TrimSpace(cfg.NamePrefix)
	}

	display := fmt.Sprintf("%s%d", nameP, index)
	email := fmt.Sprintf("%s%d@%s", emailP, index, domain)
	digits := phoneNationalDigits(index)
	phoneE164 := "+55" + digits
	phoneDisplay := formatBrazilMobileDisplay(digits)

	pw := strings.TrimSpace(cfg.Password)
	if pw == "" {
		pw = randomPasswordFromIndex(index, cfg.PasswordLen)
	}

	return Identity{
			DisplayName: display,
			GivenName:   nameP,
			FamilyName:  fmt.Sprintf("%d", index),
		},
		Contact{PhoneDisplay: phoneDisplay, PhoneE164: phoneE164},
		Credentials{Email: email, Password: pw, PasswordConfirmation: pw},
		nil
}

// phoneNationalDigits 11 dígitos: DDD 11 + 9 + sufixo 8 = índice (solpraia-load).
func phoneNationalDigits(index int) string {
	if index < 1 {
		index = 1
	}
	const maxIndex = 99_999_999
	if index > maxIndex {
		index = ((index - 1) % maxIndex) + 1
	}
	return fmt.Sprintf("119%08d", index)
}

func formatBrazilMobileDisplay(national string) string {
	national = strings.TrimSpace(national)
	if len(national) < 11 {
		return "+55" + national
	}
	return fmt.Sprintf("+55 %s %s-%s", national[:2], national[2:7], national[7:])
}

func randomPasswordFromIndex(index int, length int) string {
	if length < 8 {
		length = 12
	}
	// Senha estável por índice quando não há SOLPRAIA_SIM_PASSWORD (só dev/sim).
	rng := randFromSeed(int64(index) * 7919)
	return randomPassword(rng, length)
}

func randFromSeed(seed int64) *rand.Rand {
	return rand.New(rand.NewSource(seed))
}