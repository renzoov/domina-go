package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func hola(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hola, ", r.URL.Query().Get("nombre"))
}

func main() {
	r := httptest.NewRequest("GET", "/hola?nombre=Ana", nil)
	w := httptest.NewRecorder()
	hola(w, r)
	fmt.Println(w.Code, w.Body)
}
