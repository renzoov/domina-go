package main

import (
	"context"
	"net"
	"time"

	"google.golang.org/grpc"
)

// Servir atiende hasta que se cancela ctx. Entonces deja acabar las llamadas en curso, como mucho
// lo que diga espera, y corta lo que quede. Los flujos abiertos no acaban nunca por su cuenta.
func Servir(ctx context.Context, l net.Listener, s *grpc.Server, espera time.Duration) error {
	fallo := make(chan error, 1)
	go func() { fallo <- s.Serve(l) }()
	select {
	case err := <-fallo:
		return err
	case <-ctx.Done():
	}
	corte := time.AfterFunc(espera, s.Stop) // si GracefulStop no acaba, esto lo despierta
	defer corte.Stop()
	s.GracefulStop()
	return <-fallo
}
