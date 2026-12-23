package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
)

const direccion = "localhost:6380"

func main() {
	if len(os.Args) > 1 {
		if err := preguntar(os.Args[1:]); err != nil {
			log.Fatal(err)
		}
		return
	}
	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt)
	defer parar()
	l, err := net.Listen("tcp", direccion)
	if err != nil {
		log.Print(err)
		return
	}
	log.Println("Mini Redis en", direccion)
	if err := Servir(ctx, l, NuevoAlmacen()); err != nil {
		log.Print(err)
	}
}

// preguntar es un cliente pequeño: go run . SET nombre Ana
func preguntar(orden []string) error {
	con, err := net.Dial("tcp", direccion)
	if err != nil {
		return err
	}
	defer con.Close()
	fmt.Fprintf(con, "*%d\r\n", len(orden))
	for _, p := range orden {
		fmt.Fprintf(con, "$%d\r\n%s\r\n", len(p), p)
	}
	con.(*net.TCPConn).CloseWrite() // no hay más órdenes: el servidor responde y cierra
	_, err = io.Copy(os.Stdout, con)
	return err
}
