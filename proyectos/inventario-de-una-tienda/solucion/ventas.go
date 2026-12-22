package main

import (
	"errors"
	"fmt"
)

// Pedido es lo que quiere un cliente.
type Pedido struct {
	Nombre   string
	Unidades int
}

// Atender vende los pedidos que puede. Da lo cobrado, en céntimos, y todos los fallos juntos.
func (a *Almacen) Atender(pedidos []Pedido) (int, error) {
	cobrado := 0
	var fallos []error
	for i, p := range pedidos {
		if err := a.Vender(p.Nombre, p.Unidades); err != nil {
			fallos = append(fallos, fmt.Errorf("pedido %d, %s: %w", i+1, p.Nombre, err))
			continue
		}
		cobrado += a.productos[p.Nombre].Precio * p.Unidades
	}
	return cobrado, errors.Join(fallos...)
}
