package main

import (
	"context"
	"time"

	pb "pedidos/existencias/v1"
)

const (
	intentos = 3
	plazo    = 500 * time.Millisecond // lo que se espera en cada intento
	pausa    = 100 * time.Millisecond // entre un intento y otro
)

// Pedidos es la otra mitad: compra preguntando al servicio de existencias.
type Pedidos struct{ existencias pb.ExistenciasClient }

// Comprar aparta las unidades. Si el servicio no responde a tiempo o no está, lo intenta 3 veces
// en total. Los demás errores no se arreglan repitiendo: los devuelve enseguida.
func (p *Pedidos) Comprar(ctx context.Context, pedido, producto string, cantidad int) error {
	// Paso 4: escribe aquí
	return nil
}
