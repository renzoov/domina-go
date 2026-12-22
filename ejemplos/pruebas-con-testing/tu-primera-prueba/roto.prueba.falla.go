package main

import "testing"

func Total(n, precio int) int { return n + precio }

func TestTotal(t *testing.T) {
	got := Total(3, 5)
	if got != 15 {
		t.Errorf("Total(3, 5) = %d, quería 15", got)
	}
}
