package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func registrar(sigue http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println(r.Method, r.URL.Path)
		_ = sigue
	})
}

func main() {
	fin := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "hola") })
	w := httptest.NewRecorder()
	registrar(fin).ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	fmt.Printf("%q\n", w.Body.String())
}
