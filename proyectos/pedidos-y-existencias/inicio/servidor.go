package main

import (
	"context"

	pb "pedidos/existencias/v1"
)

// Servidor responde por gRPC con lo que sabe el almacén.
type Servidor struct {
	pb.UnimplementedExistenciasServer
	almacen *Almacen
}

// Reservar comprueba los datos y traduce cada error a su código de gRPC:
// InvalidArgument si falta algo, NotFound si no existe y FailedPrecondition si no quedan.
func (s *Servidor) Reservar(ctx context.Context, r *pb.ReservarRequest) (*pb.ReservarResponse, error) {
	// Paso 2: escribe aquí
	return &pb.ReservarResponse{}, nil
}

// Vigilar envía cuántas quedan, y otra vez cada vez que cambie, hasta que el cliente se vaya.
func (s *Servidor) Vigilar(r *pb.VigilarRequest, flujo pb.Existencias_VigilarServer) error {
	// Paso 3: escribe aquí
	return nil
}
