package main

import "testing"

func Precio(producto string, n int) int { return 5 * n }

func TestPrecio(t *testing.T) {
	got, want := Precio("té", 3), 13
	if got != want {
		t.Errorf("Precio(%q, %d) = %d, quería %d", "té", 3, got, want)
	}
}
