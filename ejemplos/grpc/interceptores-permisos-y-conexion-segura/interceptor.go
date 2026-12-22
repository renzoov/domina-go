package main

import (
	"context"
	"fmt"
	"net"

	pb "ejemplos/inventario"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func conPermiso(ctx context.Context, pregunta any, info *grpc.UnaryServerInfo, sigue grpc.UnaryHandler) (any, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	if f := md.Get("authorization"); len(f) != 1 || f[0] != "Bearer secreta" {
		return nil, status.Error(codes.Unauthenticated, "ficha no válida")
	}
	fmt.Println("pasa a", info.FullMethod)
	return sigue(ctx, pregunta)
}

type servidor struct {
	pb.UnimplementedInventarioServer
}

func (servidor) Buscar(context.Context, *pb.BuscarRequest) (*pb.BuscarResponse, error) {
	return &pb.BuscarResponse{Producto: &pb.Producto{Nombre: "té"}}, nil
}

func main() {
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Println(err)
		return
	}
	g := grpc.NewServer(grpc.ChainUnaryInterceptor(conPermiso)) // aquí van todos, en orden
	pb.RegisterInventarioServer(g, servidor{})
	go g.Serve(lis)
	defer g.Stop()
	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		fmt.Println(err)
		return
	}
	defer conn.Close()
	inv, ctx := pb.NewInventarioClient(conn), context.Background()

	_, err = inv.Buscar(ctx, &pb.BuscarRequest{Id: 7})
	fmt.Println(status.Code(err))
	ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer secreta")
	r, err := inv.Buscar(ctx, &pb.BuscarRequest{Id: 7})
	fmt.Println(r.GetProducto().GetNombre(), err)
}
