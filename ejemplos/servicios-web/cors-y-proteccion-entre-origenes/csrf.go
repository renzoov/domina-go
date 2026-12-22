package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	fin := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "ok") })
	h := http.NewCrossOriginProtection().Handler(fin)
	for _, sitio := range []string{"same-origin", "cross-site"} {
		r := httptest.NewRequest("POST", "/pagar", nil)
		r.Header.Set("Sec-Fetch-Site", sitio)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		fmt.Print(w.Code, " ")
	}
}
