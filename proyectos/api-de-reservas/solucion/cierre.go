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
	s := &http.Server{Handler: h, ReadHeaderTimeout: 5 * time.Second}
	fallo := make(chan error, 1)
	go func() { fallo <- s.Serve(l) }()

	select {
	case err := <-fallo: // no llegó a arrancar, o se rompió
		return err
	case <-ctx.Done():
	}
	// ctx ya está cancelado: la espera necesita uno nuevo
	plazo, cancelar := context.WithTimeout(context.Background(), espera)
	defer cancelar()
	if err := s.Shutdown(plazo); err != nil {
		s.Close() // se acabó el tiempo: corta lo que quede
		return err
	}
	return nil
}
