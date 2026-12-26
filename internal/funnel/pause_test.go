package funnel

import (
	"testing"
	"time"
)

func TestFormatWaitDuration(t *testing.T) {
	cases := []struct {
		d    time.Duration
		want string
	}{
		{500 * time.Millisecond, "500ms"},
		{1500 * time.Millisecond, "1.5s"},
		{3 * time.Second, "3s"},
	}
	for _, c := range cases {
		if got := formatWaitDuration(c.d); got != c.want {
			t.Fatalf("%v: got %q want %q", c.d, got, c.want)
		}
	}
}