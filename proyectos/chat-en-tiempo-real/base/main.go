package main

import (
	_ "embed"
	"io"
	"log"
	"net/http"
	"time"
)

//go:embed pagina.html
var pagina string

func main() {
	rutas := http.NewServeMux()
	rutas.Handle("GET /chat", Atender(NuevaSala()))
	rutas.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, pagina)
	})
	s := &http.Server{Addr: "localhost:8080", Handler: rutas, ReadHeaderTimeout: 5 * time.Second}
	log.Println("Abre http://localhost:8080 en dos pestañas")
	log.Fatal(s.ListenAndServe())
}
