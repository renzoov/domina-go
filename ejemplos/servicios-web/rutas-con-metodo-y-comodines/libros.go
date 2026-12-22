package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	libros := map[string]string{"7": "Rayuela"}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /libros/{id}", func(w http.ResponseWriter, r *http.Request) {
		titulo, ok := libros[r.PathValue("id")]
		if !ok {
			http.Error(w, "no existe", http.StatusNotFound)
			return
		}
		fmt.Fprintln(w, titulo)
	})

	for _, ruta := range []string{"/libros/7", "/libros/8"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", ruta, nil))
		fmt.Print(w.Code, " ", w.Body)
	}
}
