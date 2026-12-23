package main

import (
	"log"
	"net/http"
	"time"
)

func main() {
	a, err := Abrir("enlaces.db")
	if err != nil {
		log.Fatal(err)
	}
	defer a.Cerrar()

	s := &http.Server{Addr: "localhost:8080", Handler: Servidor(a), ReadHeaderTimeout: 5 * time.Second}
	log.Println("En marcha: http://localhost:8080")
	log.Fatal(s.ListenAndServe())
}
