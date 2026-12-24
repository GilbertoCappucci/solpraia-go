package expect

import (
	"github.com/solpraia/solpraia-go/internal/agentlog"
	"github.com/solpraia/solpraia-go/internal/client"
	"github.com/solpraia/solpraia-go/internal/metrics"
)

// Step names one HTTP call and the status the planner already chose.
type Step struct {
	Label      string
	StatusCode int
}

// Checker logs contract mismatches and records metrics.
type Checker struct {
	Log  *agentlog.Agent
	Coll *metrics.Collector
}

// Assert compares actual HTTP outcome with the pre-planned expectation.
func (c *Checker) Assert(step Step, res client.Result, err error) bool {
	ok := err == nil && res.StatusCode == step.StatusCode
	failed := !ok

	if c.Log != nil {
		c.Log.Step(step.Label, step.StatusCode)
	}

	if c.Coll != nil {
		code := res.StatusCode
		if err != nil {
			code = 0
		}
		c.Coll.Record(code, res.Latency, failed)
	}

	if ok {
		if c.Log != nil {
			c.Log.OK(step.Label, res.StatusCode, res.Latency)
		}
		return true
	}

	detail := ""
	got := res.StatusCode
	if err != nil {
		detail = err.Error()
		got = 0
	} else {
		detail = truncate(string(res.Body), 120)
	}

	if c.Log != nil {
		c.Log.Alert(step.Label, step.StatusCode, got, detail)
	} else if failed {
		// fallback without agent logger
		_ = detail
	}

	return false
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}