package funnel

import (
	"fmt"
	"time"
)

// Pause espera e informa na saída padrão (feedback do simulador humano).
func Pause(label string, d time.Duration) {
	if d <= 0 {
		return
	}
	fmt.Printf("[simulate] esperando %s — %s\n", formatWaitDuration(d), label)
	time.Sleep(d)
}

func formatWaitDuration(d time.Duration) string {
	ms := d.Milliseconds()
	if ms < 1000 {
		return fmt.Sprintf("%dms", ms)
	}
	sec := d.Seconds()
	if sec == float64(int64(sec)) {
		return fmt.Sprintf("%ds", int(sec))
	}
	return fmt.Sprintf("%.1fs", sec)
}