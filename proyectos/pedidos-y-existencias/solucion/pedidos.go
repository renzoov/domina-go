package main

import (
	"context"
	"time"

	pb "pedidos/existencias/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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
	peticion := &pb.ReservarRequest{Pedido: pedido, Producto: producto, Cantidad: int32(cantidad)}
	var err error
	for i := range intentos {
		if i > 0 {
			select {
			case <-time.After(pausa):
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		corto, cancelar := context.WithTimeout(ctx, plazo)
		_, err = p.existencias.Reservar(corto, peticion) // el mismo pedido: repetir es seguro
		cancelar()
		if c := status.Code(err); c != codes.Unavailable && c != codes.DeadlineExceeded {
			return err
		}
		if ctx.Err() != nil {
			return err // se acabó el tiempo de quien nos llama
		}
	}
	return err
}
