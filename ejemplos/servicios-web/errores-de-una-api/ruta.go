package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
)

var ErrNoExiste = errors.New("no existe")

type ruta func(w http.ResponseWriter, r *http.Request) error

func (f ruta) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	err := f(w, r)
	if err == nil {
		return
	}
	codigo, texto := http.StatusInternalServerError, "algo falló"
	if errors.Is(err, ErrNoExiste) {
		codigo, texto = http.StatusNotFound, "no existe"
	}
	fmt.Println("registro:", r.URL.Path, err) // aquí iría slog
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(codigo)
	json.NewEncoder(w).Encode(map[string]string{"error": texto})
}

func verLibro(w http.ResponseWriter, r *http.Request) error {
	return fmt.Errorf("libro 7: %w", ErrNoExiste)
}

func main() {
	w := httptest.NewRecorder()
	ruta(verLibro).ServeHTTP(w, httptest.NewRequest("GET", "/libros/7", nil))
	fmt.Print(w.Code, " ", w.Body)
}
