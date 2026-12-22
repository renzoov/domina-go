package main

import (
	"crypto/subtle"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

func conClave(clave string, sigue http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Clave")), []byte(clave)) != 1 {
			http.Error(w, "sin permiso", http.StatusUnauthorized)
			return
		}
		sigue.ServeHTTP(w, r)
	})
}

func main() {
	secreto := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "tesoro") })
	h := conClave("abc", secreto)
	for _, c := range []string{"abc", "mal"} {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("X-Clave", c)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		fmt.Println(w.Code, strings.TrimSpace(w.Body.String()))
	}
}
