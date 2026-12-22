package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "inicio") })
	mux.HandleFunc("GET /{pagina}", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, r.PathValue("pagina")) })
	for _, ruta := range []string{"/", "/ayuda", "/a/b"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", ruta, nil))
		fmt.Print(w.Code, " ")
	}
}
