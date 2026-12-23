package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"
)

func main() {
	ejemplo := flag.Int("ejemplo", 0, "arranca también este número de servidores de prueba")
	flag.Parse()
	direcciones := flag.Args()
	for i := range *ejemplo {
		direcciones = append(direcciones, deEjemplo(i+1))
	}
	if len(direcciones) == 0 {
		log.Fatal("uso: balanceador -ejemplo 3, o balanceador http://localhost:9001 http://localhost:9002")
	}
	g, err := NuevoGrupo(direcciones...)
	if err != nil {
		log.Fatal(err)
	}
	go g.Vigilar(context.Background(), 2*time.Second)

	s := &http.Server{Addr: "localhost:8080", Handler: Balanceador(g), ReadHeaderTimeout: 5 * time.Second}
	log.Println("En marcha: http://localhost:8080 reparte entre", direcciones)
	log.Fatal(s.ListenAndServe())
}

// deEjemplo arranca un servidor que dice su número y da su dirección.
func deEjemplo(n int) string {
	l, err := net.Listen("tcp", fmt.Sprintf("localhost:%d", 9000+n))
	if err != nil {
		log.Fatal(err)
	}
	h := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprintln(w, "Te atiende el servidor", n) })
	go func() { log.Fatal(http.Serve(l, h)) }()
	return "http://" + l.Addr().String()
}
