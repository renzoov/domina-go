package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

type Saludo string

func (s Saludo) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, string(s), " ", r.Method)
}

func main() {
	var h http.Handler = Saludo("hola")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/", nil))
	fmt.Println(w.Body)
}
