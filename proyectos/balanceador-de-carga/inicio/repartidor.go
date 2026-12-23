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
	// Paso 2: escribe aquí
	return nil, ErrNadie
}
