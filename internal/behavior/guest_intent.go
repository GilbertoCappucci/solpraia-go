package behavior

import (
	"math/rand"

	"github.com/solpraia/solpraia-go/internal/config"
)

// Branch is the guest's high-level plan after landing.
type Branch int

const (
	BranchBounce Branch = iota
	BranchStay
	BranchRegister
	BranchLogin
)

// RegisterPlan expectations for registerAccount attempts.
type RegisterPlan struct {
	CollisionFirst bool
	Expect201      bool // false when only testing collision then success on retry
}

// LoginPlan expectations for loginWithPassword.
type LoginPlan struct {
	WrongPassword bool
}

// GuestIntent is decided at session start (agent already "knows" expected statuses).
type GuestIntent struct {
	Branch   Branch
	Register RegisterPlan
	Login    LoginPlan
}

// PlanGuestIntent rolls branch weights and sub-plans from config + rng.
func PlanGuestIntent(rng *rand.Rand) GuestIntent {
	edges := config.Behavior().Landing.Edges
	total := edges.Bounce + edges.Stay + edges.Register + edges.Login
	if total <= 0 {
		total = 1
	}
	roll := rng.Float64() * total

	var intent GuestIntent
	switch {
	case roll < edges.Bounce:
		intent.Branch = BranchBounce
	case roll < edges.Bounce+edges.Stay:
		intent.Branch = BranchStay
	case roll < edges.Bounce+edges.Stay+edges.Register:
		intent.Branch = BranchRegister
		reg := config.Behavior().Register
		intent.Register.CollisionFirst = rng.Float64() < reg.CollisionFirst
	default:
		intent.Branch = BranchLogin
		login := config.Behavior().Login
		intent.Login.WrongPassword = rng.Float64() < login.WrongPassword
	}

	return intent
}