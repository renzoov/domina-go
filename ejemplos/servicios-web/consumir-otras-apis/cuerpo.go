package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func estado(direccion string) (int, error) {
	resp, err := http.Get(direccion)
	if err != nil {
		return 0, err
	}
	return resp.StatusCode, nil
}

func main() {
	s := httptest.NewServer(http.NotFoundHandler())
	defer s.Close()
	fmt.Println(estado(s.URL))
}
