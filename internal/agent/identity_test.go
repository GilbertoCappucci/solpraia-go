package agent

import "testing"

func TestPhoneDigitsSeries(t *testing.T) {
	t.Parallel()

	if got := phoneDigits(1); got != "11123456789" {
		t.Fatalf("admin1 phone: got %q", got)
	}
	if got := phoneDigits(2); got != "111234567891" {
		t.Fatalf("admin2 phone: got %q", got)
	}
	if got := phoneDigits(100); got != "223456781" {
		t.Fatalf("admin100 phone: got %q", got)
	}
}