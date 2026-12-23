package main

import (
	"errors"
	"net/http"
)

var ErrNadie = errors.New("no queda ningún servidor vivo")

// Repartidor manda cada petición a un servidor del grupo.
type Repartidor struct {
	grupo *Grupo
	red   http.RoundTripper // quien hace el viaje de verdad
}

// RoundTrip envía la petición al servidor elegido. Si no responde, lo marca como caído y,
// cuando repetir no hace daño, prueba con el siguiente.
func (t *Repartidor) RoundTrip(r *http.Request) (*http.Response, error) {
	repetible := (r.Method == http.MethodGet || r.Method == http.MethodHead) && (r.Body == nil || r.Body == http.NoBody)
	for {
		s := t.grupo.Elegir()
		if s == nil {
			return nil, ErrNadie
		}
		copia := r.Clone(r.Context()) // un RoundTripper no debe cambiar la petición que recibe
		copia.URL.Scheme, copia.URL.Host, copia.Host = s.URL.Scheme, s.URL.Host, s.URL.Host
		respuesta, err := t.red.RoundTrip(copia)
		if err == nil {
			return respuesta, nil
		}
		if r.Context().Err() != nil {
			return nil, err // se fue el cliente: el servidor no tiene la culpa
		}
		s.Vivo.Store(false)
		if !repetible {
			return nil, err
		}
	}
}
