package agent

import (
	"strings"
	"testing"
)

func TestPhoneNationalDigitsSeries(t *testing.T) {
	t.Parallel()

	cases := []struct {
		index int
		want  string
	}{
		{1, "11900000001"},
		{2, "11900000002"},
		{3, "11900000003"},
		{100, "11900000100"},
	}
	for _, tc := range cases {
		if got := phoneNationalDigits(tc.index); got != tc.want {
			t.Fatalf("admin%d national digits: got %q want %q", tc.index, got, tc.want)
		}
	}
}

func TestPhoneE164LengthWithinRustValidator(t *testing.T) {
	t.Parallel()

	cfg := IdentityConfig{EmailDomain: "example.com", Password: "x"}
	for _, index := range []int{1, 50, 100, 500, 10_000} {
		phone := NewIdentity(index, cfg).Phone
		if !strings.HasPrefix(phone, "+55") {
			t.Fatalf("admin%d: phone %q missing +55", index, phone)
		}
		digits := strings.TrimPrefix(phone, "+")
		if len(digits) < 12 || len(digits) > 13 {
			t.Fatalf("admin%d: E.164 digit count %d out of BR mobile range for %q", index, len(digits), phone)
		}
		national := strings.TrimPrefix(phone, "+55")
		if len(national) != 11 {
			t.Fatalf("admin%d: want 11 national digits, got %d in %q", index, len(national), phone)
		}
		if national[2] != '9' {
			t.Fatalf("admin%d: BR mobile should have 9 after DDD, got %q", index, national)
		}
	}
}