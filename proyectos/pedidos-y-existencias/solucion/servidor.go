package main

import (
	"context"
	"errors"

	pb "pedidos/existencias/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Servidor responde por gRPC con lo que sabe el almacén.
type Servidor struct {
	pb.UnimplementedExistenciasServer
	almacen *Almacen
}

// Reservar comprueba los datos y traduce cada error a su código de gRPC:
// InvalidArgument si falta algo, NotFound si no existe y FailedPrecondition si no quedan.
func (s *Servidor) Reservar(ctx context.Context, r *pb.ReservarRequest) (*pb.ReservarResponse, error) {
	if r.GetPedido() == "" || r.GetProducto() == "" || r.GetCantidad() < 1 {
		return nil, status.Error(codes.InvalidArgument, "hacen falta un pedido, un producto y una cantidad")
	}
	quedan, err := s.almacen.Reservar(r.GetPedido(), r.GetProducto(), int(r.GetCantidad()))
	switch {
	case errors.Is(err, ErrNoExiste):
		return nil, status.Error(codes.NotFound, err.Error())
	case errors.Is(err, ErrNoHay):
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	case err != nil:
		return nil, status.Error(codes.Internal, "algo falló")
	}
	return &pb.ReservarResponse{Quedan: int32(quedan)}, nil
}

// Vigilar envía cuántas quedan, y otra vez cada vez que cambie, hasta que el cliente se vaya.
func (s *Servidor) Vigilar(r *pb.VigilarRequest, flujo pb.Existencias_VigilarServer) error {
	// Primero se apunta y después mira: así no se pierde un cambio entre las dos cosas
	cambios, dejar := s.almacen.Atender(r.GetProducto())
	defer dejar()
	for {
		quedan, err := s.almacen.Quedan(r.GetProducto())
		if err != nil {
			return status.Error(codes.NotFound, err.Error())
		}
		if err := flujo.Send(&pb.VigilarResponse{Quedan: int32(quedan)}); err != nil {
			return err
		}
		select {
		case <-cambios:
		case <-flujo.Context().Done():
			return status.FromContextError(flujo.Context().Err()).Err()
		}
	}
}
