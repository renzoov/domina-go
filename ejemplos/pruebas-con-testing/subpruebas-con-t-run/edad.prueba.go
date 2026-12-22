package main

import (
	"errors"
	"strconv"
	"testing"
)

func LeerEdad(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, errors.New("no es un número")
	}
	if n < 0 {
		return 0, errors.New("negativa")
	}
	return n, nil
}

func TestLeerEdad(t *testing.T) {
	casos := []struct {
		nombre, entra string
		want          int
		falla         bool
	}{
		{"normal", "30", 30, false},
		{"vacío", "", 0, true},
		{"negativo", "-4", 0, true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := LeerEdad(c.entra)
			if (err != nil) != c.falla {
				t.Fatalf("LeerEdad(%q) error = %v, ¿quería error? %t", c.entra, err, c.falla)
			}
			if got != c.want {
				t.Errorf("LeerEdad(%q) = %d, quería %d", c.entra, got, c.want)
			}
		})
	}
}
