package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /libros/{id}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "libro ", r.PathValue("id"))
	})
	mux.HandleFunc("GET /libros/nuevo", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "formulario")
	})
	for _, ruta := range []string{"/libros/7", "/libros/nuevo"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", ruta, nil))
		fmt.Println(w.Body)
	}
}
