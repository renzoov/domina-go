package main

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

// Rutas da la API. Se pone detrás de ConUsuario, así que siempre hay un usuario.
//
//	POST   /reservas        {"sala", "inicio", "fin"}  →  201 con la reserva
//	DELETE /reservas/{id}                              →  204
//
// Errores: 400 datos malos, 403 no es tuya, 404 no existe, 409 ocupada, 500 lo demás.
func Rutas(a *Almacen) http.Handler {
	rutas := http.NewServeMux()
	falla := func(w http.ResponseWriter, err error) {
		codigo := http.StatusInternalServerError
		switch {
		case errors.Is(err, ErrDatos):
			codigo = http.StatusBadRequest
		case errors.Is(err, ErrPermiso):
			codigo = http.StatusForbidden
		case errors.Is(err, ErrNoExiste):
			codigo = http.StatusNotFound
		case errors.Is(err, ErrOcupada):
			codigo = http.StatusConflict
		default:
			slog.Error("petición fallida", "error", err)
			err = errors.New("algo falló")
		}
		http.Error(w, err.Error(), codigo)
	}

	rutas.HandleFunc("POST /reservas", func(w http.ResponseWriter, r *http.Request) {
		var nueva Reserva
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<14)).Decode(&nueva); err != nil {
			falla(w, ErrDatos)
			return
		}
		nueva.Dueño = Quien(r.Context()).Nombre // nunca el que diga la petición
		if err := nueva.Validar(time.Now()); err != nil {
			falla(w, err)
			return
		}
		nueva, err := a.Reservar(r.Context(), nueva)
		if err != nil {
			falla(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(nueva)
	})
	rutas.HandleFunc("DELETE /reservas/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			falla(w, ErrNoExiste)
			return
		}
		reserva, err := a.Buscar(r.Context(), id)
		if err == nil && !Quien(r.Context()).PuedeCancelar(reserva) {
			err = ErrPermiso
		}
		if err == nil {
			err = a.Borrar(r.Context(), id)
		}
		if err != nil {
			falla(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return rutas
}
