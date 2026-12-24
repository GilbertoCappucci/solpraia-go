package behavior

import (
	"github.com/solpraia/solpraia-go/internal/agent"
	"github.com/solpraia/solpraia-go/internal/auth"
	"github.com/solpraia/solpraia-go/internal/registry"
)

func loginExpectedStatus(plan LoginPlan, id agent.Identity, reg *registry.Registry) int {
	if plan.WrongPassword {
		return 422
	}
	if reg != nil && reg.HasAccount(id) {
		return 200
	}
	return 422
}

func collisionExpectedStatus(collision auth.RegisterPlan, reg *registry.Registry) int {
	if !collision.Intentional || reg == nil {
		return 201
	}
	switch collision.Field {
	case "email":
		if _, ok := reg.OwnerByEmail(collision.Body["email"]); ok {
			return 422
		}
	case "phone":
		if _, ok := reg.OwnerByPhone(collision.Body["phone"]); ok {
			return 422
		}
	}
	return 201
}