package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

type Capa func(http.Handler) http.Handler

func envolver(h http.Handler, capas ...Capa) http.Handler {
	return h
}

func pone(nombre string) Capa {
	return func(sigue http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Print(nombre, " ")
			sigue.ServeHTTP(w, r)
		})
	}
}

func main() {
	fin := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { fmt.Println("ruta") })
	h := envolver(fin, pone("registro"), pone("sesión"))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
}
