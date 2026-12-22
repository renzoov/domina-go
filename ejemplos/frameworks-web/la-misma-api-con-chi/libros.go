package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/go-chi/chi/v5"
)

type Libro struct {
	ID     string `json:"id"`
	Titulo string `json:"titulo"`
}

var libros = map[string]Libro{"1": {"1", "Rayuela"}}

func ver(w http.ResponseWriter, r *http.Request) {
	l, ok := libros[chi.URLParam(r, "id")] // también vale r.PathValue("id")
	if !ok {
		http.Error(w, "no existe", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(l)
}

func conSesion(sigue http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := r.Cookie("sesion"); err != nil {
			http.Error(w, "entra primero", http.StatusUnauthorized)
			return
		}
		sigue.ServeHTTP(w, r)
	})
}

func rutas() http.Handler {
	r := chi.NewRouter()
	r.Get("/libros/{id}", ver)
	r.Group(func(r chi.Router) {
		r.Use(conSesion) // solo para las de este grupo
		r.Delete("/libros/{id}", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})
	})
	return r
}

func main() {
	for _, metodo := range []string{"GET", "DELETE"} {
		w := httptest.NewRecorder()
		rutas().ServeHTTP(w, httptest.NewRequest(metodo, "/libros/1", nil))
		fmt.Print(w.Code, " ", w.Body)
	}
}
