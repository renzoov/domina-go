package main

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

type Pedido struct {
	ID        int
	Articulos []string
	Precios   map[string]int
}

func TestPedido(t *testing.T) {
	want := Pedido{7, []string{"té", "pan"}, map[string]int{"té": 250}}
	got := Pedido{7, []string{"té", "pan"}, map[string]int{"té": 250}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("pedido distinto (-quería +salió):\n%s", diff)
	}
}
