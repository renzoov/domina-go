package main

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
)

// Servidor responde a tres rutas:
//
//	POST /enlaces            {"url": "https://…"}  →  201 {"codigo": "k7m2xq"}
//	GET  /enlaces/{codigo}   →  200 {"visitas": 3}
//	GET  /{codigo}           →  302 hacia la dirección larga
//
// Los errores salen como {"error": "…"}: 400 si el dato está mal, 404 si no existe, 500 si falla la base.
func Servidor(a *Almacen) http.Handler {
	rutas := http.NewServeMux()
	responde := func(w http.ResponseWriter, codigo int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(codigo)
		json.NewEncoder(w).Encode(v)
	}
	falla := func(w http.ResponseWriter, err error) {
		codigo, texto := http.StatusInternalServerError, "algo falló"
		switch {
		case errors.Is(err, ErrDireccion):
			codigo, texto = http.StatusBadRequest, err.Error()
		case errors.Is(err, ErrNoExiste):
			codigo, texto = http.StatusNotFound, err.Error()
		default:
			slog.Error("petición fallida", "error", err) // el detalle es para ti, no para quien pregunta
		}
		responde(w, codigo, map[string]string{"error": texto})
	}

	rutas.HandleFunc("POST /enlaces", func(w http.ResponseWriter, r *http.Request) {
		var datos struct{ URL string }
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<14)).Decode(&datos); err != nil {
			falla(w, ErrDireccion)
			return
		}
		dir, err := Validar(datos.URL)
		if err != nil {
			falla(w, err)
			return
		}
		codigo, err := a.Guardar(r.Context(), dir)
		if err != nil {
			falla(w, err)
			return
		}
		responde(w, http.StatusCreated, map[string]string{"codigo": codigo})
	})
	rutas.HandleFunc("GET /enlaces/{codigo}", func(w http.ResponseWriter, r *http.Request) {
		n, err := a.Visitas(r.Context(), r.PathValue("codigo"))
		if err != nil {
			falla(w, err)
			return
		}
		responde(w, http.StatusOK, map[string]int{"visitas": n})
	})
	rutas.HandleFunc("GET /{codigo}", func(w http.ResponseWriter, r *http.Request) {
		dir, err := a.Visitar(r.Context(), r.PathValue("codigo"))
		if err != nil {
			falla(w, err)
			return
		}
		http.Redirect(w, r, dir, http.StatusFound)
	})
	return rutas
}
