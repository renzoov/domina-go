package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func noEsta(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "no existe")
	w.WriteHeader(http.StatusNotFound)
}

func main() {
	w := httptest.NewRecorder()
	noEsta(w, httptest.NewRequest("GET", "/", nil))
	fmt.Println(w.Code)
}
