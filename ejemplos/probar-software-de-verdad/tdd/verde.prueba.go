package main

import (
	"strings"
	"testing"
)

var tabla = []struct {
	valor int
	letra string
}{{10, "X"}, {9, "IX"}, {5, "V"}, {4, "IV"}, {1, "I"}}

func Romano(n int) string {
	var b strings.Builder
	for _, t := range tabla {
		for n >= t.valor {
			b.WriteString(t.letra)
			n -= t.valor
		}
	}
	return b.String()
}

func TestRomano(t *testing.T) {
	for n, want := range map[int]string{1: "I", 2: "II", 4: "IV", 9: "IX", 14: "XIV", 38: "XXXVIII"} {
		if got := Romano(n); got != want {
			t.Errorf("Romano(%d) = %q, quería %q", n, got, want)
		}
	}
}
