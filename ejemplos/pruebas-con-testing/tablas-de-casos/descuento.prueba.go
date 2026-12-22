package main

import "testing"

func Descuento(total int, socio bool) int {
	if socio && total >= 100 {
		return total * 90 / 100
	}
	return total
}

func TestDescuento(t *testing.T) {
	casos := []struct {
		nombre string
		total  int
		socio  bool
		want   int
	}{
		{"sin ser socio", 200, false, 200},
		{"socio, compra grande", 200, true, 180},
		{"socio, justo en el límite", 100, true, 90},
		{"socio, por debajo", 99, true, 99},
	}
	for _, c := range casos {
		if got := Descuento(c.total, c.socio); got != c.want {
			t.Errorf("%s: Descuento(%d, %t) = %d, quería %d", c.nombre, c.total, c.socio, got, c.want)
		}
	}
}
