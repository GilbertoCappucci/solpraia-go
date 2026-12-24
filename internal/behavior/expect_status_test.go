package behavior

import (
	"testing"

	"github.com/solpraia/solpraia-go/internal/agent"
	"github.com/solpraia/solpraia-go/internal/auth"
	"github.com/solpraia/solpraia-go/internal/registry"
)

func TestLoginExpectedStatus(t *testing.T) {
	id := agent.Identity{Index: 2, Email: "admin2@x.com", Phone: "+5511999999992", Name: "Admin2"}
	reg := registry.New()
	reg.Mark(id)

	if got := loginExpectedStatus(LoginPlan{}, id, reg); got != 200 {
		t.Fatalf("known account: got %d want 200", got)
	}
	if got := loginExpectedStatus(LoginPlan{}, agent.Identity{Index: 3, Email: "admin3@x.com"}, reg); got != 422 {
		t.Fatalf("unknown account: got %d want 422", got)
	}
	if got := loginExpectedStatus(LoginPlan{WrongPassword: true}, id, reg); got != 422 {
		t.Fatalf("wrong password: got %d want 422", got)
	}
}

func TestCollisionExpectedStatus(t *testing.T) {
	reg := registry.New()
	other := agent.Identity{Index: 5, Email: "admin5@x.com", Phone: "+5511955555555"}
	reg.Mark(other)

	collision := auth.RegisterPlan{
		Intentional: true,
		Field:       "email",
		Body:        map[string]string{"email": other.Email},
	}
	if got := collisionExpectedStatus(collision, reg); got != 422 {
		t.Fatalf("duplicate email: got %d want 422", got)
	}

	collision.Body["email"] = "nobody@x.com"
	if got := collisionExpectedStatus(collision, reg); got != 201 {
		t.Fatalf("unknown email: got %d want 201", got)
	}
}