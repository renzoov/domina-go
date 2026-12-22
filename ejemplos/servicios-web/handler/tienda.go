package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

type Tienda struct{ nombre string }

func (t *Tienda) inicio(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Bienvenida a ", t.nombre)
}

func main() {
	t := &Tienda{nombre: "La Esquina"}
	var h http.Handler = http.HandlerFunc(t.inicio) // un método también vale

	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	fmt.Println(w.Body)
}
