package agentlog

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

// Registry holds one logger/stats block per agent ID.
type Registry struct {
	mu     sync.Mutex
	agents map[int]*Agent
}

// Agent logs activity for a single synthetic user.
type Agent struct {
	ID int

	mu       sync.Mutex
	sessions int
	requests int
	errors   int
	alerts   int
	current  string
	lastOK   string
}

// NewRegistry prepares loggers for agent IDs 1..vus.
func NewRegistry(vus int) *Registry {
	r := &Registry{agents: make(map[int]*Agent, vus)}
	for i := 1; i <= vus; i++ {
		r.agents[i] = &Agent{ID: i}
	}
	return r
}

// For returns the logger for an agent (fallback ID for unknown).
func (r *Registry) For(id int) *Agent {
	r.mu.Lock()
	defer r.mu.Unlock()
	if a, ok := r.agents[id]; ok {
		return a
	}
	a := &Agent{ID: id}
	r.agents[id] = a
	return a
}

// Doing logs what the agent is doing right now.
func (a *Agent) Doing(message string) {
	a.mu.Lock()
	a.current = message
	a.mu.Unlock()
	a.emit("%s", message)
}

// Step logs an HTTP step with expected status.
func (a *Agent) Step(label string, expectStatus int) {
	a.Doing(fmt.Sprintf("%s (esperado HTTP %d)", label, expectStatus))
}

// OK logs a successful step outcome.
func (a *Agent) OK(label string, status int, latency time.Duration) {
	a.mu.Lock()
	a.requests++
	a.lastOK = label
	a.current = fmt.Sprintf("concluído: %s", label)
	a.mu.Unlock()
	a.emit("ok %s → %d em %s", label, status, latency.Round(time.Millisecond))
}

// SessionStart marks a new guest/auth session.
func (a *Agent) SessionStart(plan string) {
	a.mu.Lock()
	a.sessions++
	a.mu.Unlock()
	a.emit("— nova sessão — %s", plan)
}

// Alert logs contract or flow failure.
func (a *Agent) Alert(label string, expect, got int, detail string) {
	a.mu.Lock()
	a.errors++
	a.alerts++
	a.mu.Unlock()
	fmt.Fprintf(os.Stderr, "[agent %d] ALERT %s esperado=%d obtido=%d %s\n", a.ID, label, expect, got, detail)
}

// Fail logs non-HTTP flow errors (bootstrap, verify).
func (a *Agent) Fail(step, detail string) {
	a.mu.Lock()
	a.errors++
	a.alerts++
	a.mu.Unlock()
	fmt.Fprintf(os.Stderr, "[agent %d] FALHA %s: %s\n", a.ID, step, detail)
}

// RecordRequest updates counters (when not using OK/Alert paths).
func (a *Agent) RecordRequest(failed bool) {
	a.mu.Lock()
	a.requests++
	if failed {
		a.errors++
	}
	a.mu.Unlock()
}

// Stats is a point-in-time snapshot for summaries.
type Stats struct {
	ID       int
	Sessions int
	Requests int
	Errors   int
	Alerts   int
	Current  string
	LastOK   string
}

func (a *Agent) Snapshot() Stats {
	a.mu.Lock()
	defer a.mu.Unlock()
	return Stats{
		ID:       a.ID,
		Sessions: a.sessions,
		Requests: a.requests,
		Errors:   a.errors,
		Alerts:   a.alerts,
		Current:  a.current,
		LastOK:   a.lastOK,
	}
}

// PrintPerAgentSummary writes one line per agent after the global summary.
func (r *Registry) PrintPerAgentSummary(w io.Writer) {
	r.mu.Lock()
	ids := make([]int, 0, len(r.agents))
	for id := range r.agents {
		ids = append(ids, id)
	}
	r.mu.Unlock()

	sortInts(ids)
	fmt.Fprintln(w, "────────── por agente ──────────")
	for _, id := range ids {
		st := r.For(id).Snapshot()
		fmt.Fprintf(w,
			"[agent %d] sessões=%d requests=%d errors=%d alerts=%d último_ok=%q agora=%q\n",
			st.ID, st.Sessions, st.Requests, st.Errors, st.Alerts, st.LastOK, st.Current,
		)
	}
}

func (a *Agent) emit(format string, args ...any) {
	ts := time.Now().Format("15:04:05")
	fmt.Printf("[%s] [agent %d] %s\n", ts, a.ID, fmt.Sprintf(format, args...))
}

func sortInts(s []int) {
	for i := 0; i < len(s); i++ {
		for j := i + 1; j < len(s); j++ {
			if s[j] < s[i] {
				s[i], s[j] = s[j], s[i]
			}
		}
	}
}