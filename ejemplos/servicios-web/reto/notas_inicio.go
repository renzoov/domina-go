package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
)

type Nota struct {
	ID    int    `json:"id"`
	Texto string `json:"texto"`
}

type API struct {
	mu    sync.Mutex
	notas []Nota
}

func (a *API) Rutas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /notas", a.crear)
	mux.HandleFunc("GET /notas/{id}", a.ver)
	return mux
}

func (a *API) crear(w http.ResponseWriter, r *http.Request) {
}

func (a *API) ver(w http.ResponseWriter, r *http.Request) {
}

func main() {
	h := (&API{}).Rutas()
	pide := func(metodo, ruta, cuerpo string) {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo)))
		fmt.Println(w.Code, strings.TrimSpace(w.Body.String()))
	}
	pide("POST", "/notas", `{"texto":"comprar pan"}`)
	pide("POST", "/notas", `{"texto":" "}`)
	pide("GET", "/notas/1", "")
	pide("GET", "/notas/9", "")
}
