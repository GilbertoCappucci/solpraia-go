package metrics

import (
	"fmt"
	"sort"
	"sync"
	"time"
)

// Collector aggregates request outcomes from concurrent workers.
type Collector struct {
	mu sync.Mutex

	requests   int
	errors     int
	statusHist map[int]int
	latencies  []time.Duration
}

// NewCollector returns an empty collector.
func NewCollector() *Collector {
	return &Collector{
		statusHist: make(map[int]int),
	}
}

// Record adds one completed request observation.
func (c *Collector) Record(statusCode int, latency time.Duration, failed bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.requests++
	if failed {
		c.errors++
	}
	if statusCode > 0 {
		c.statusHist[statusCode]++
	}
	c.latencies = append(c.latencies, latency)
}

// Summary is a printable report of the run.
type Summary struct {
	Requests      int
	Errors        int
	Duration      time.Duration
	ReqPerSec     float64
	StatusCounts  map[int]int
	LatencyP50    time.Duration
	LatencyP95    time.Duration
	LatencyP99    time.Duration
	LatencyMin    time.Duration
	LatencyMax    time.Duration
}

// Snapshot computes statistics (safe to call once workers finished).
func (c *Collector) Snapshot(runDuration time.Duration) Summary {
	c.mu.Lock()
	defer c.mu.Unlock()

	s := Summary{
		Requests:     c.requests,
		Errors:       c.errors,
		Duration:     runDuration,
		StatusCounts: copyStatus(c.statusHist),
	}

	if runDuration > 0 {
		s.ReqPerSec = float64(c.requests) / runDuration.Seconds()
	}

	if len(c.latencies) == 0 {
		return s
	}

	sorted := append([]time.Duration(nil), c.latencies...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })

	s.LatencyMin = sorted[0]
	s.LatencyMax = sorted[len(sorted)-1]
	s.LatencyP50 = percentile(sorted, 0.50)
	s.LatencyP95 = percentile(sorted, 0.95)
	s.LatencyP99 = percentile(sorted, 0.99)

	return s
}

func copyStatus(in map[int]int) map[int]int {
	out := make(map[int]int, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func percentile(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(float64(len(sorted)-1) * p)
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

// Format writes a human-readable summary line block.
func (s Summary) Format() string {
	return fmt.Sprintf(
		"requests=%d errors=%d duration=%s rps=%.2f\n"+
			"latency min=%s p50=%s p95=%s p99=%s max=%s\n"+
			"status %v",
		s.Requests, s.Errors, s.Duration.Round(time.Millisecond), s.ReqPerSec,
		s.LatencyMin.Round(time.Millisecond),
		s.LatencyP50.Round(time.Millisecond),
		s.LatencyP95.Round(time.Millisecond),
		s.LatencyP99.Round(time.Millisecond),
		s.LatencyMax.Round(time.Millisecond),
		s.StatusCounts,
	)
}