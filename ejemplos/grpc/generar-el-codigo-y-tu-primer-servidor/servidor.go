package main

import (
	"context"
	"fmt"
	"net"

	pb "ejemplos/inventario"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type servidor struct {
	pb.UnimplementedInventarioServer
	productos map[int64]*pb.Producto
}

func (s *servidor) Buscar(_ context.Context, r *pb.BuscarRequest) (*pb.BuscarResponse, error) {
	return &pb.BuscarResponse{Producto: s.productos[r.GetId()]}, nil
}

func main() {
	lis, err := net.Listen("tcp", "127.0.0.1:0") // 0: un puerto libre
	if err != nil {
		fmt.Println(err)
		return
	}
	g := grpc.NewServer()
	pb.RegisterInventarioServer(g, &servidor{productos: map[int64]*pb.Producto{7: {Id: 7, Nombre: "té", Precio: 250}}})
	go g.Serve(lis)
	defer g.GracefulStop() // termina lo que haya a medias

	// Y para probarlo, un cliente en el mismo programa
	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		fmt.Println(err)
		return
	}
	defer conn.Close()
	r, err := pb.NewInventarioClient(conn).Buscar(context.Background(), &pb.BuscarRequest{Id: 7})
	fmt.Println(r.GetProducto().GetNombre(), r.GetProducto().GetPrecio(), err)
}
