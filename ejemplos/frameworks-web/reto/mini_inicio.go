package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

type Fallo struct {
	Codigo int
	Texto  string
}

func (f Fallo) Error() string { return f.Texto }

type Ruta func(w http.ResponseWriter, r *http.Request) error
type Capa func(http.Handler) http.Handler

type App struct {
	mux   *http.ServeMux
	capas []Capa
}

func Nueva() *App { return &App{mux: http.NewServeMux()} }

func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) { a.mux.ServeHTTP(w, r) }

func (a *App) Usar(c Capa) {}

func (a *App) Ruta(patron string, f Ruta) {
	a.mux.HandleFunc(patron, func(w http.ResponseWriter, r *http.Request) {
		f(w, r) // ¿y si devuelve un error?
	})
}

func main() {
	a := Nueva()
	a.Ruta("GET /publica", func(w http.ResponseWriter, r *http.Request) error {
		_, err := fmt.Fprint(w, "hola")
		return err
	})
	a.Usar(func(sigue http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Capa", "sí")
			sigue.ServeHTTP(w, r)
		})
	})
	a.Ruta("GET /falta", func(http.ResponseWriter, *http.Request) error { return Fallo{404, "no existe"} })
	a.Ruta("GET /rota", func(http.ResponseWriter, *http.Request) error { return errors.New("clave de la base de datos") })

	for _, ruta := range []string{"/publica", "/falta", "/rota"} {
		w := httptest.NewRecorder()
		a.ServeHTTP(w, httptest.NewRequest("GET", ruta, nil))
		fmt.Printf("%d %q %s\n", w.Code, w.Header().Get("X-Capa"), strings.TrimSpace(w.Body.String()))
	}
}
