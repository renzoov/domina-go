package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hola", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Hola desde Go")
	})
	servidor := httptest.NewServer(mux) // un servidor real, en un puerto libre
	defer servidor.Close()

	resp, err := http.Get(servidor.URL + "/hola")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()
	cuerpo, _ := io.ReadAll(resp.Body)
	fmt.Println(resp.StatusCode, string(cuerpo))
}
