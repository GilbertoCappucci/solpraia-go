package simdb

import "testing"

func TestSwapDatabaseName(t *testing.T) {
	in := "postgres://u:p@127.0.0.1:5432/solpraia_rust_simulator?sslmode=disable"
	want := "postgres://u:p@127.0.0.1:5432/solpraia_rust?sslmode=disable"
	if got := swapDatabaseName(in, "solpraia_rust"); got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}