package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

func sumar(w http.ResponseWriter, r *http.Request) {
	var p struct{ A, B int }
	_ = p
	w.Header().Set("Content-Type", "application/json")
}

func main() {
	for _, cuerpo := range []string{`{"a":2,"b":3}`, `hola`} {
		w := httptest.NewRecorder()
		sumar(w, httptest.NewRequest("POST", "/sumar", strings.NewReader(cuerpo)))
		fmt.Println(w.Code, w.Header().Get("Content-Type"), strings.TrimSpace(w.Body.String()))
	}
}
