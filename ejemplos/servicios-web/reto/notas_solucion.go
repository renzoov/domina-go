package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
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
	var n Nota
	if err := json.NewDecoder(r.Body).Decode(&n); err != nil {
		http.Error(w, "JSON no válido", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(n.Texto) == "" {
		http.Error(w, "falta el texto", http.StatusUnprocessableEntity)
		return
	}
	a.mu.Lock()
	n.ID = len(a.notas) + 1
	a.notas = append(a.notas, n)
	a.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(n)
}

func (a *API) ver(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	a.mu.Lock()
	defer a.mu.Unlock()
	if err != nil || id < 1 || id > len(a.notas) {
		http.Error(w, "no existe", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(a.notas[id-1])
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
