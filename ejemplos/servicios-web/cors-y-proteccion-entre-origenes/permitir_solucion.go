package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
)

func cors(permitidos []string, sigue http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Origin")
		if o := r.Header.Get("Origin"); slices.Contains(permitidos, o) {
			w.Header().Set("Access-Control-Allow-Origin", o)
		}
		sigue.ServeHTTP(w, r)
	})
}

func main() {
	fin := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {})
	h := cors([]string{"https://tienda.com"}, fin)
	for _, o := range []string{"https://tienda.com", "https://mala.com"} {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("Origin", o)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		fmt.Printf("%q\n", w.Header().Get("Access-Control-Allow-Origin"))
	}
}
