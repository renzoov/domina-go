package main

// Pedido es lo que quiere un cliente.
type Pedido struct {
	Nombre   string
	Unidades int
}

// Atender vende los pedidos que puede. Da lo cobrado, en céntimos, y todos los fallos juntos.
func (a *Almacen) Atender(pedidos []Pedido) (int, error) {
	// Paso 6: escribe aquí
	return 0, nil
}
