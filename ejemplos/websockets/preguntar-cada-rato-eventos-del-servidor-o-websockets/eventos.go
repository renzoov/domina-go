package main

import (
	"bufio"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

func eventos(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	c := http.NewResponseController(w)
	for _, precio := range []int{250, 260} {
		fmt.Fprintf(w, "data: %d\n\n", precio) // la línea vacía cierra el evento
		c.Flush()                              // que salga ya
	}
}

func main() {
	s := httptest.NewServer(http.HandlerFunc(eventos))
	defer s.Close()
	resp, err := http.Get(s.URL)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()
	for l := bufio.NewScanner(resp.Body); l.Scan(); {
		if t, ok := strings.CutPrefix(l.Text(), "data: "); ok {
			fmt.Println("llegó", t)
		}
	}
}
