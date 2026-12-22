package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"
)

func registrar(sigue http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		sigue.ServeHTTP(w, r)
		tardo := time.Since(inicio)
		fmt.Println(r.Method, r.URL.Path, "¿menos de un segundo?", tardo < time.Second)
	})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hola", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "hola")
	})
	h := registrar(mux) // todas las rutas, de una vez
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/hola", nil))
}
