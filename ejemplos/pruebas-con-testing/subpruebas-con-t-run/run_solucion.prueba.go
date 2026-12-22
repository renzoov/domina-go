package main

import "testing"

func Par(n int) bool { return n%2 == 0 }

func TestPar(t *testing.T) {
	casos := map[string]struct {
		n    int
		want bool
	}{
		"cero": {0, true},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			if got := Par(c.n); got != c.want {
				t.Errorf("Par(%d) = %t, quería %t", c.n, got, c.want)
			}
		})
	}
}
