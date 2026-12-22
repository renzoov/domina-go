package main

import "testing"

func Envio(total int, urgente bool) int {
	if urgente {
		return 20
	}
	if total >= 100 {
		return 0
	}
	return 8
}

func TestEnvio(t *testing.T) {
	casos := []struct {
		total   int
		urgente bool
		want    int
	}{
		{50, false, 8},
		{50, true, 20},
		{100, false, 0},
	}
	for _, c := range casos {
		if got := Envio(c.total, c.urgente); got != c.want {
			t.Errorf("Envio(%d, %t) = %d, quería %d", c.total, c.urgente, got, c.want)
		}
	}
}
