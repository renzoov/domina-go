package main

import (
	"context"
	"fmt"
	"net"
	"time"

	pb "ejemplos/inventario"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type servidor struct {
	pb.UnimplementedInventarioServer
}

func (servidor) Buscar(ctx context.Context, r *pb.BuscarRequest) (*pb.BuscarResponse, error) {
	switch r.GetId() {
	case 0:
		return nil, status.Error(codes.InvalidArgument, "falta el id")
	case 7:
		return &pb.BuscarResponse{Producto: &pb.Producto{Id: 7, Nombre: "té"}}, nil
	case 8: // uno lento
		<-ctx.Done()
		return nil, status.FromContextError(ctx.Err()).Err()
	}
	return nil, status.Errorf(codes.NotFound, "no hay producto %d", r.GetId())
}

func main() {
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Println(err)
		return
	}
	g := grpc.NewServer()
	pb.RegisterInventarioServer(g, servidor{})
	go g.Serve(lis)
	defer g.Stop()
	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		fmt.Println(err)
		return
	}
	defer conn.Close()
	inv := pb.NewInventarioClient(conn)

	for _, id := range []int64{7, 0, 99, 8} {
		ctx, cancelar := context.WithTimeout(context.Background(), 500*time.Millisecond)
		_, err := inv.Buscar(ctx, &pb.BuscarRequest{Id: id})
		cancelar()
		fmt.Println(id, status.Code(err)) // OK si no hay error
	}
}
