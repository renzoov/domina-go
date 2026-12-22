package main

import "testing"

func TestInforme(t *testing.T) {
	if testing.Short() {
		t.Skip("lenta: usa una base de datos real")
	}
	t.Log("aquí iría la prueba lenta")
}
