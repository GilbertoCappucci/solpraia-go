package simulator

import "testing"

func TestPhoneNationalDigits(t *testing.T) {
	if phoneNationalDigits(1) != "11900000001" {
		t.Fatal(phoneNationalDigits(1))
	}
	if phoneNationalDigits(2) != "11900000002" {
		t.Fatal(phoneNationalDigits(2))
	}
}