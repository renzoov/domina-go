package main

import (
	"context"
	"net"
	"testing"

	pb "ejemplos/inventario"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

type servidor struct {
	pb.UnimplementedInventarioServer
}

func (servidor) Buscar(_ context.Context, r *pb.BuscarRequest) (*pb.BuscarResponse, error) {
	if r.GetId() != 7 {
		return nil, status.Error(codes.NotFound, "no existe")
	}
	return &pb.BuscarResponse{Producto: &pb.Producto{Id: 7, Nombre: "té"}}, nil
}

func cliente(t *testing.T) pb.InventarioClient {
	t.Helper()
	lis := bufconn.Listen(1 << 20)
	g := grpc.NewServer()
	pb.RegisterInventarioServer(g, servidor{})
	go g.Serve(lis)
	t.Cleanup(g.Stop)
	conn, err := grpc.NewClient("passthrough:///memoria",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return pb.NewInventarioClient(conn)
}

func TestBuscar(t *testing.T) {
	inv := cliente(t)
	r, err := inv.Buscar(t.Context(), &pb.BuscarRequest{Id: 7})
	if err != nil || r.GetProducto().GetNombre() != "té" {
		t.Errorf("Buscar(7) = %v, %v", r, err)
	}
	if _, err := inv.Buscar(t.Context(), &pb.BuscarRequest{Id: 99}); status.Code(err) != codes.NotFound {
		t.Errorf("Buscar(99): código %v, quería NotFound", status.Code(err))
	}
}
