package main

import "testing"

func Romano(n int) string { return "" }

func TestRomano(t *testing.T) {
	if got := Romano(1); got != "I" {
		t.Errorf("Romano(1) = %q, quería %q", got, "I")
	}
}
