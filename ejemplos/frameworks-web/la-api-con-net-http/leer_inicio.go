package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

func leer[T any](r *http.Request) (T, error) {
	var v T
	return v, nil
}

type Libro struct {
	Titulo string `json:"titulo"`
}

func main() {
	r := httptest.NewRequest("POST", "/", strings.NewReader(`{"titulo":"Rayuela"}`))
	l, err := leer[Libro](r)
	fmt.Println(l.Titulo, err)
	r = httptest.NewRequest("POST", "/", strings.NewReader(`{"precio":3}`))
	_, err = leer[Libro](r)
	fmt.Println(err)
}
