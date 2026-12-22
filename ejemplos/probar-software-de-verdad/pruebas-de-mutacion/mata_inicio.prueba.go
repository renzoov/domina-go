package main

import "testing"

func Nota(n int) string {
	switch {
	case n < 0 || n > 20:
		return "no válida"
	case n >= 11:
		return "aprobado"
	}
	return "suspenso"
}

func TestNota(t *testing.T) {
	for n, want := range map[int]string{
		15: "aprobado",
		5:  "suspenso",
	} {
		if got := Nota(n); got != want {
			t.Errorf("Nota(%d) = %q, quería %q", n, got, want)
		}
	}
}
