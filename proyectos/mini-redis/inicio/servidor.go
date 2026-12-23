package main

import (
	"context"
	"net"
)

// Servir acepta conexiones y atiende cada una en su goroutine. Al cancelar ctx, deja de aceptar,
// cierra las que haya, espera a que terminen y da nil.
func Servir(ctx context.Context, l net.Listener, a *Almacen) error {
	// Paso 5: escribe aquí
	return l.Close()
}
