package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	a, err := Abrir("reservas.db")
	if err != nil {
		log.Fatal(err)
	}
	defer a.Cerrar()

	// Solo para probar en tu PC. En un servidor de verdad, cada clave es larga, al azar y está fuera del código
	claves := Claves{Huella("clave-de-ana"): {Nombre: "ana"}, Huella("clave-de-jefa"): {Nombre: "jefa", Admin: true}}

	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()
	l, err := net.Listen("tcp", "localhost:8080")
	if err != nil {
		log.Print(err)
		return
	}
	log.Println("En marcha: http://localhost:8080. Ctrl+C para cerrar")
	if err := Servir(ctx, l, ConUsuario(claves, Rutas(a)), 10*time.Second); err != nil {
		log.Print(err)
		return
	}
	log.Println("Cerrado sin cortar a nadie")
}
