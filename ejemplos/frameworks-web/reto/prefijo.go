package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	dentro := http.NewServeMux()
	dentro.HandleFunc("GET /libros", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, r.URL.Path) })
	fuera := http.NewServeMux()
	fuera.Handle("/v1/", http.StripPrefix("/v1", dentro))
	w := httptest.NewRecorder()
	fuera.ServeHTTP(w, httptest.NewRequest("GET", "/v1/libros", nil))
	fmt.Println(w.Code, w.Body)
}
