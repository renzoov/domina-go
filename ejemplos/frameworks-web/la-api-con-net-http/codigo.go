package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /libros/{id}", func(w http.ResponseWriter, r *http.Request) {
		if _, err := strconv.Atoi(r.PathValue("id")); err != nil {
			http.Error(w, "id no válido", http.StatusBadRequest)
			return
		}
		http.Error(w, "no existe", http.StatusNotFound)
	})
	for _, ruta := range []string{"/libros/x", "/libros/3"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", ruta, nil))
		fmt.Print(w.Code, " ")
	}
}
