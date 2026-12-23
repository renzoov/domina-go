package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"time"

	pb "pedidos/existencias/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const direccion = "localhost:50051"

func main() {
	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt)
	defer parar()
	if err := ejecutar(ctx, os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func ejecutar(ctx context.Context, args []string) error {
	if len(args) == 1 && args[0] == "existencias" {
		l, err := net.Listen("tcp", direccion)
		if err != nil {
			return err
		}
		s := grpc.NewServer()
		pb.RegisterExistenciasServer(s, &Servidor{almacen: NuevoAlmacen(map[string]int{"teclado": 10, "raton": 3})})
		log.Println("Existencias en", direccion)
		return Servir(ctx, l, s, 3*time.Second)
	}

	// Sin cifrar, porque todo está en tu PC. Entre máquinas distintas, usa TLS
	con, err := grpc.NewClient(direccion, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer con.Close()
	cliente := pb.NewExistenciasClient(con)

	switch {
	case len(args) == 4 && args[0] == "comprar":
		n, err := strconv.Atoi(args[3])
		if err != nil {
			return err
		}
		if err := (&Pedidos{cliente}).Comprar(ctx, args[1], args[2], n); err != nil {
			return err
		}
		fmt.Println("Pedido", args[1], "confirmado")
		return nil
	case len(args) == 2 && args[0] == "vigilar":
		flujo, err := cliente.Vigilar(ctx, &pb.VigilarRequest{Producto: args[1]})
		if err != nil {
			return err
		}
		for {
			r, err := flujo.Recv()
			if err != nil {
				return err
			}
			fmt.Println("Quedan", r.GetQuedan())
		}
	}
	return fmt.Errorf("uso: existencias | comprar PEDIDO PRODUCTO CANTIDAD | vigilar PRODUCTO")
}
