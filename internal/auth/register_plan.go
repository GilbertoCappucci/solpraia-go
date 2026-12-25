package auth

import (
	"encoding/json"
	"math/rand"
	"strings"

	"github.com/solpraia/solpraia-go/internal/agent"
	"github.com/solpraia/solpraia-go/internal/registry"
)

// RegisterPlan is one registerAccount attempt (valid or intentional collision).
type RegisterPlan struct {
	Own         agent.Identity
	Body        map[string]string
	Intentional bool
	Field       string // "email", "phone", or ""
}

// PlanRegister chooses valid own data or a duplicate field from another known account.
func PlanRegister(
	self agent.Identity,
	idCfg agent.IdentityConfig,
	reg *registry.Registry,
	rng *rand.Rand,
	collisionRate float64,
) RegisterPlan {
	password := idCfg.Password
	body := registerBody(self, password)
	plan := RegisterPlan{
		Own:  self,
		Body: body,
	}

	if collisionRate <= 0 || rng.Float64() >= collisionRate {
		return plan
	}

	others := reg.RegisteredIndicesExcept(self.Index)
	if len(others) == 0 {
		return plan
	}
	targetIdx := others[rng.Intn(len(others))]
	target := agent.NewIdentity(targetIdx, idCfg)

	if rng.Intn(2) == 0 {
		plan.Body["email"] = target.Email
		plan.Intentional = true
		plan.Field = "email"
	} else {
		plan.Body["phone"] = target.Phone
		plan.Intentional = true
		plan.Field = "phone"
	}

	return plan
}

func registerBody(id agent.Identity, password string) map[string]string {
	return map[string]string{
		"name":                  id.Name,
		"email":                 id.Email,
		"phone":                 id.Phone,
		"password":              password,
		"password_confirmation": password,
	}
}

// validationErrors extracts Laravel-style 422 errors map.
func validationErrors(body []byte) map[string][]string {
	var payload struct {
		Errors map[string][]string `json:"errors"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil
	}
	return payload.Errors
}

func fieldHasTaken(errors map[string][]string, field string) bool {
	msgs, ok := errors[field]
	if !ok {
		return false
	}
	for _, m := range msgs {
		lm := strings.ToLower(m)
		if containsTaken(lm) {
			return true
		}
	}
	return false
}

func containsTaken(s string) bool {
	return containsAny(s,
		"already been taken",
		"has already been taken",
		"já está em uso",
		"já foi",
		"already registered",
	)
}

func containsAny(s string, parts ...string) bool {
	for _, p := range parts {
		if p != "" && strings.Contains(s, p) {
			return true
		}
	}
	return false
}

// OwnAccountDuplicate reports whether a 422 means this agent's e-mail or phone is already registered.
func OwnAccountDuplicate(body []byte, self agent.Identity) bool {
	errs := validationErrors(body)
	if errs == nil {
		return looksLikeDuplicate(body)
	}
	emailTaken := fieldHasTaken(errs, "email")
	phoneTaken := fieldHasTaken(errs, "phone")
	// E-mail duplicado no nosso POST ⇒ conta deste adminN já existe.
	if emailTaken {
		return true
	}
	// Só telefone em uso: outro usuário ou colisão — não inferir que login com nosso e-mail vai funcionar.
	if phoneTaken {
		return false
	}
	return looksLikeDuplicate(body)
}