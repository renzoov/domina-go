package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /transferir", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "hecho")
	})
	h := http.NewCrossOriginProtection().Handler(mux)

	r := httptest.NewRequest("POST", "https://banco.com/transferir", nil)
	r.Header.Set("Origin", "https://mala.com")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	fmt.Println(w.Code)
}
