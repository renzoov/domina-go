package main

import (
	"context"
	"net"
	"net/http"
	"time"
)

// Servir atiende peticiones hasta que se cancela ctx. Entonces deja de aceptar nuevas y espera
// a que terminen las que hay, como mucho lo que diga espera. Si todo acaba bien, da nil.
func Servir(ctx context.Context, l net.Listener, h http.Handler, espera time.Duration) error {
	// Paso 5: escribe aquí
	return l.Close()
}
