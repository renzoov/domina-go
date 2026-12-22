package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
)

type Libro struct {
	ID     int    `json:"id"`
	Titulo string `json:"titulo"`
}

var libros = map[int]Libro{1: {1, "Rayuela"}}

func ver(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		responder(w, http.StatusBadRequest, map[string]string{"error": "id no válido"})
		return
	}
	l, ok := libros[id]
	if !ok {
		responder(w, http.StatusNotFound, map[string]string{"error": "no existe"})
		return
	}
	responder(w, http.StatusOK, l)
}

func responder(w http.ResponseWriter, codigo int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(codigo)
	json.NewEncoder(w).Encode(v)
}

func rutas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /libros/{id}", ver)
	return mux
}

func main() {
	for _, ruta := range []string{"/libros/1", "/libros/9"} {
		w := httptest.NewRecorder()
		rutas().ServeHTTP(w, httptest.NewRequest("GET", ruta, nil))
		fmt.Print(w.Code, " ", w.Body)
	}
}
