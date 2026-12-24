package auth

import (
	"math/rand"
	"testing"

	"github.com/solpraia/solpraia-go/internal/agent"
	"github.com/solpraia/solpraia-go/internal/registry"
)

func TestPlanRegisterIntentionalCollision(t *testing.T) {
	t.Parallel()

	reg := registry.New()
	reg.Mark(agent.NewIdentity(1, agent.IdentityConfig{EmailDomain: "example.com", Password: "x"}))
	reg.Mark(agent.NewIdentity(2, agent.IdentityConfig{EmailDomain: "example.com", Password: "x"}))

	self := agent.NewIdentity(3, agent.IdentityConfig{EmailDomain: "example.com", Password: "pass"})
	rng := rand.New(rand.NewSource(1))

	var collisions int
	for i := 0; i < 200; i++ {
		idCfg := agent.IdentityConfig{EmailDomain: "example.com", Password: "pass"}
		plan := PlanRegister(self, idCfg, reg, rng, 1.0)
		if plan.Intentional {
			collisions++
			if plan.Body["email"] == self.Email && plan.Body["phone"] == self.Phone {
				t.Fatal("collision plan should change email or phone")
			}
		}
	}
	if collisions == 0 {
		t.Fatal("expected intentional collisions with rate 1.0")
	}
}