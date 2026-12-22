package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func capa(nombre string, sigue http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Print(nombre, "> ")
		sigue.ServeHTTP(w, r)
		fmt.Print("<", nombre, " ")
	})
}

func main() {
	fin := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { fmt.Print("ruta ") })
	h := capa("A", capa("B", fin))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
}
