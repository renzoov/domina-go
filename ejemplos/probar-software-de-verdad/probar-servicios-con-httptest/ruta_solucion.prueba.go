package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func rutas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /doble/{n}", func(w http.ResponseWriter, r *http.Request) {
		n, err := strconv.Atoi(r.PathValue("n"))
		if err != nil {
			http.Error(w, "no es un número", http.StatusBadRequest)
			return
		}
		fmt.Fprint(w, n*2)
	})
	return mux
}

func pedir(ruta string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	rutas().ServeHTTP(w, httptest.NewRequest("GET", ruta, nil))
	return w
}

func TestDoble(t *testing.T) {
	if w := pedir("/doble/21"); w.Code != 200 || w.Body.String() != "42" {
		t.Errorf("código %d y cuerpo %q, quería 200 y 42", w.Code, w.Body)
	}
	if w := pedir("/doble/x"); w.Code != 400 {
		t.Errorf("código %d, quería 400", w.Code)
	}
}
