package main

import (
	"bufio"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

func avisos(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	control := http.NewResponseController(w)

	for _, estado := range []string{"preparando", "en camino", "entregado"} {
		if r.Context().Err() != nil {
			return // cerró la página
		}
		fmt.Fprintf(w, "data: %s\n\n", estado)
		if err := control.Flush(); err != nil { // que salga ya
			return
		}
	}
}

func main() {
	s := httptest.NewServer(http.HandlerFunc(avisos))
	defer s.Close()
	resp, err := http.Get(s.URL)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()
	lineas := bufio.NewScanner(resp.Body)
	for lineas.Scan() {
		if dato, ok := strings.CutPrefix(lineas.Text(), "data: "); ok {
			fmt.Println("llegó:", dato)
		}
	}
}
