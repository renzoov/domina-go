package main

import (
	"context"
	"fmt"
	"net"
	"time"

	pb "ejemplos/inventario"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

type servidor struct {
	pb.UnimplementedInventarioServer
}

func (servidor) Buscar(ctx context.Context, r *pb.BuscarRequest) (*pb.BuscarResponse, error) {
	fin, hay := ctx.Deadline() // el plazo de quien llama, en otro equipo
	fmt.Println("servidor: ¿hay plazo?", hay, "¿menos de 2 s?", time.Until(fin) < 2*time.Second)
	md, _ := metadata.FromIncomingContext(ctx)
	fmt.Println("servidor: petición", md.Get("peticion"))
	return &pb.BuscarResponse{Producto: &pb.Producto{Id: r.GetId(), Nombre: "té"}}, nil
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
	inv := pb.NewInventarioClient(conn) // uno para todo el programa

	ctx, cancelar := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancelar()
	ctx = metadata.AppendToOutgoingContext(ctx, "peticion", "a81")
	r, err := inv.Buscar(ctx, &pb.BuscarRequest{Id: 7})
	fmt.Println("cliente:", r.GetProducto().GetNombre(), err)
}
