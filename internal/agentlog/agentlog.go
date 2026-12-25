package agentlog

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// AbortFunc stops the entire run (all agents). Set on Registry via SetAbortController.
type AbortFunc func(agentID int, reason string)

// Registry holds one logger/stats block per agent ID.
type Registry struct {
	mu     sync.Mutex
	agents           map[int]*Agent
	file             *os.File
	abort            AbortFunc
	abortReason      string
	abortOriginAgent int
}

// Agent logs activity for a single synthetic user.
type Agent struct {
	ID int

	runLog   io.Writer
	abort    AbortFunc
	mu       sync.Mutex
	sessions int
	requests int
	errors   int
	alerts    int
	current   string
	lastOK    string
	lastFatal string
}

// NewRegistry prepares loggers for agent IDs 1..vus.
func NewRegistry(vus int) *Registry {
	r := &Registry{agents: make(map[int]*Agent, vus)}
	for i := 1; i <= vus; i++ {
		r.agents[i] = &Agent{ID: i, runLog: r.file}
	}
	return r
}

// SetRunLog opens path (truncate) and mirrors agent lines + final report there.
func (r *Registry) SetRunLog(path string) error {
	if dir := filepath.Dir(path); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if r.file != nil {
		_ = r.file.Close()
	}
	r.file = f
	for _, a := range r.agents {
		a.runLog = f
	}
	return nil
}

// CloseRunLog closes the run log file if open.
func (r *Registry) CloseRunLog() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.file != nil {
		_ = r.file.Close()
		r.file = nil
	}
	for _, a := range r.agents {
		a.runLog = nil
	}
}

// RunLogPath returns the open run log path, or "".
func (r *Registry) RunLogPath() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.file == nil {
		return ""
	}
	return r.file.Name()
}

// SetAbortController wires fail-fast: only Fail on an agent stops the whole run (Alert is recoverable).
func (r *Registry) SetAbortController(abort AbortFunc) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.abort = func(agentID int, reason string) {
		if r.abortReason == "" {
			r.abortReason = reason
			r.abortOriginAgent = agentID
		}
		if abort != nil {
			abort(agentID, reason)
		}
	}
	for _, a := range r.agents {
		a.abort = r.abort
	}
}

// AbortReason is the first fail-fast message that stopped the run.
func (r *Registry) AbortReason() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.abortReason
}

// AbortOriginAgent is the agent ID that triggered fail-fast (0 if unknown).
func (r *Registry) AbortOriginAgent() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.abortOriginAgent
}

// For returns the logger for an agent (fallback ID for unknown).
func (r *Registry) For(id int) *Agent {
	r.mu.Lock()
	defer r.mu.Unlock()
	if a, ok := r.agents[id]; ok {
		if a.abort == nil {
			a.abort = r.abort
		}
		return a
	}
	a := &Agent{ID: id, runLog: r.file, abort: r.abort}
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

// SessionEnd logs that the agent finished its work (e.g. single-session journey).
func (a *Agent) SessionEnd(reason string) {
	a.mu.Lock()
	a.current = reason
	a.mu.Unlock()
	a.emit("— agente encerrado — %s", reason)
}

// Alert logs a contract mismatch (HTTP status differed from the plan). The guest agent may replan;
// this does not stop other VUs.
func (a *Agent) Alert(label string, expect, got int, detail string) {
	a.mu.Lock()
	a.alerts++
	a.mu.Unlock()
	line := fmt.Sprintf("ALERT %s esperado=%d obtido=%d %s", label, expect, got, detail)
	fmt.Fprintf(os.Stderr, "[agent %d] %s\n", a.ID, line)
	a.mirror(line)
}

// Fail logs non-HTTP flow errors (bootstrap, verify).
func (a *Agent) Fail(step, detail string) {
	a.mu.Lock()
	a.errors++
	a.alerts++
	a.mu.Unlock()
	line := fmt.Sprintf("FALHA %s: %s", step, detail)
	a.mu.Lock()
	a.lastFatal = line
	a.mu.Unlock()
	fmt.Fprintf(os.Stderr, "[agent %d] %s\n", a.ID, line)
	a.mirror(line)
	a.stopRun(fmt.Sprintf("agent %d: FALHA %s — %s", a.ID, step, detail))
}

func (a *Agent) stopRun(reason string) {
	if a.abort != nil {
		a.abort(a.ID, reason)
	}
}

// Interrupted logs that this agent stopped because another agent failed (no extra alert count).
func (a *Agent) Interrupted(reason string) {
	a.mu.Lock()
	a.current = reason
	a.mu.Unlock()
	a.emit("— interrompido (fail-fast) — %s", reason)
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
	LastOK    string
	LastFatal string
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
		Current:   a.current,
		LastOK:    a.lastOK,
		LastFatal: a.lastFatal,
	}
}

// RunTotals aggregates per-agent counters.
type RunTotals struct {
	Sessions int
	Requests int
	Errors   int
	Alerts   int
}

// Totals sums snapshots across agents.
func (r *Registry) Totals() RunTotals {
	r.mu.Lock()
	ids := make([]int, 0, len(r.agents))
	for id := range r.agents {
		ids = append(ids, id)
	}
	r.mu.Unlock()

	var t RunTotals
	sortInts(ids)
	for _, id := range ids {
		st := r.For(id).Snapshot()
		t.Sessions += st.Sessions
		t.Requests += st.Requests
		t.Errors += st.Errors
		t.Alerts += st.Alerts
	}
	return t
}

// WriteRunHeader logs a run-level line (stdout is unchanged).
func (r *Registry) WriteRunHeader(line string) {
	r.writeRunMeta(line)
}

// PrintGlobalSummary prints metrics block plus agent alert totals.
func (r *Registry) PrintGlobalSummary(w io.Writer, metricsBlock string) {
	t := r.Totals()
	fmt.Fprintln(w, "────────── resumo global ──────────")
	fmt.Fprint(w, metricsBlock)
	if metricsBlock != "" && metricsBlock[len(metricsBlock)-1] != '\n' {
		fmt.Fprintln(w)
	}
	fmt.Fprintf(w,
		"agentes: sessões=%d requests=%d errors=%d alerts=%d\n",
		t.Sessions, t.Requests, t.Errors, t.Alerts,
	)
	if reason := r.AbortReason(); reason != "" {
		fmt.Fprintf(w, "fail-fast origem=agent %d\n  %s\n", r.AbortOriginAgent(), reason)
	}
}

// WriteFinalReport appends global + per-agent summaries to the run log file.
func (r *Registry) WriteFinalReport(metricsBlock string) {
	r.mu.Lock()
	f := r.file
	r.mu.Unlock()
	if f == nil {
		return
	}
	r.PrintGlobalSummary(f, metricsBlock)
	r.PrintPerAgentSummary(f)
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
	origin := r.AbortOriginAgent()
	for _, id := range ids {
		st := r.For(id).Snapshot()
		tag := ""
		if origin > 0 && id == origin {
			tag = "  ← origem fail-fast"
		}
		fmt.Fprintf(w,
			"[agent %d] sessões=%d requests=%d errors=%d alerts=%d último_ok=%q agora=%q%s\n",
			st.ID, st.Sessions, st.Requests, st.Errors, st.Alerts, st.LastOK, st.Current, tag,
		)
		if st.LastFatal != "" {
			fmt.Fprintf(w, "          último_erro: %s\n", st.LastFatal)
		}
	}
}

func (a *Agent) emit(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	ts := time.Now().Format("15:04:05")
	fmt.Printf("[%s] [agent %d] %s\n", ts, a.ID, msg)
	a.mirror(msg)
}

func (a *Agent) mirror(body string) {
	if a.runLog == nil {
		return
	}
	ts := time.Now().Format("15:04:05")
	fmt.Fprintf(a.runLog, "[%s] [agent %d] %s\n", ts, a.ID, body)
}

func (r *Registry) writeRunMeta(line string) {
	r.mu.Lock()
	f := r.file
	r.mu.Unlock()
	if f == nil {
		return
	}
	ts := time.Now().Format("15:04:05")
	fmt.Fprintf(f, "[%s] %s\n", ts, line)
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