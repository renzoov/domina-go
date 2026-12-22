package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"

	pb "ejemplos/inventario"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type servidor struct {
	pb.UnimplementedInventarioServer
}

func (servidor) Vigilar(_ *pb.VigilarRequest, f grpc.ServerStreamingServer[pb.VigilarResponse]) error {
	for _, p := range []int64{250, 260} {
		if err := f.Send(&pb.VigilarResponse{Precio: p}); err != nil {
			return err // se fue
		}
	}
	return nil // terminar es cerrar el flujo
}

func (servidor) Subir(f grpc.ClientStreamingServer[pb.SubirRequest, pb.SubirResponse]) error {
	var n int32
	for {
		_, err := f.Recv()
		if errors.Is(err, io.EOF) {
			return f.SendAndClose(&pb.SubirResponse{Cuantos: n})
		}
		if err != nil {
			return err
		}
		n++
	}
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
	inv, ctx := pb.NewInventarioClient(conn), context.Background()

	precios, err := inv.Vigilar(ctx, &pb.VigilarRequest{Id: 7})
	for err == nil {
		var r *pb.VigilarResponse
		if r, err = precios.Recv(); err == nil {
			fmt.Println("precio", r.GetPrecio())
		}
	}
	fmt.Println("terminó bien:", errors.Is(err, io.EOF))

	subida, err := inv.Subir(ctx)
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, n := range []string{"té", "pan"} {
		subida.Send(&pb.SubirRequest{Producto: &pb.Producto{Nombre: n}})
	}
	r, err := subida.CloseAndRecv()
	fmt.Println("guardados", r.GetCuantos(), err)
}
