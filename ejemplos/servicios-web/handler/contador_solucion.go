package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
)

type Contador struct {
	n atomic.Int64
}

func (c *Contador) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "visita ", c.n.Add(1))
}

func main() {
	c := &Contador{}
	for range 3 {
		w := httptest.NewRecorder()
		c.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
		fmt.Println(w.Body)
	}
}
