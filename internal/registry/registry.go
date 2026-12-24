package registry

import (
	"sync"

	"github.com/solpraia/solpraia-go/internal/agent"
)

// Registry tracks which synthetic admin identities are known registered in the current run
// (and from prior successful register/login), used for realistic duplicate collisions.
type Registry struct {
	mu     sync.RWMutex
	emails map[string]int
	phones map[string]int
}

// New returns an empty registry.
func New() *Registry {
	return &Registry{
		emails: make(map[string]int),
		phones: make(map[string]int),
	}
}

// Mark records a successful registration or login for an agent index.
func (r *Registry) Mark(id agent.Identity) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.emails[id.Email] = id.Index
	r.phones[id.Phone] = id.Index
}

// OwnerByEmail returns agent index if the e-mail is known registered.
func (r *Registry) OwnerByEmail(email string) (int, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	idx, ok := r.emails[email]
	return idx, ok
}

// OwnerByPhone returns agent index if the phone is known registered.
func (r *Registry) OwnerByPhone(phone string) (int, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	idx, ok := r.phones[phone]
	return idx, ok
}

// HasAccount reports whether this agent identity was successfully registered or logged in this run.
func (r *Registry) HasAccount(id agent.Identity) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	idx, ok := r.emails[id.Email]
	return ok && idx == id.Index
}

// RegisteredIndicesExcept returns indices with known accounts, excluding skip.
func (r *Registry) RegisteredIndicesExcept(skip int) []int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	seen := make(map[int]struct{})
	var out []int
	for _, idx := range r.emails {
		if idx == skip {
			continue
		}
		if _, ok := seen[idx]; ok {
			continue
		}
		seen[idx] = struct{}{}
		out = append(out, idx)
	}
	return out
}