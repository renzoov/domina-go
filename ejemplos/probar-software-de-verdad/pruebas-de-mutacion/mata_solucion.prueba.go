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
		11: "aprobado",
		0:  "suspenso",
		20: "aprobado",
		-1: "no válida",
		21: "no válida",
	} {
		if got := Nota(n); got != want {
			t.Errorf("Nota(%d) = %q, quería %q", n, got, want)
		}
	}
}
