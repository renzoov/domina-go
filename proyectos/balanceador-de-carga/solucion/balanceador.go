package main

import (
	"errors"
	"log/slog"
	"net/http"
	"net/http/httputil"
)

// Balanceador recibe las peticiones de fuera y las pasa al grupo con un proxy inverso.
// Si no queda nadie vivo responde 503; si un servidor falla, 502.
func Balanceador(g *Grupo) http.Handler {
	return &httputil.ReverseProxy{
		Rewrite:   func(p *httputil.ProxyRequest) { p.SetXForwarded() }, // a dónde va lo decide el repartidor
		Transport: &Repartidor{g, http.DefaultTransport},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			if r.Context().Err() != nil {
				return // no queda nadie a quien responder
			}
			slog.Warn("petición sin respuesta", "ruta", r.URL.Path, "error", err)
			codigo := http.StatusBadGateway
			if errors.Is(err, ErrNadie) {
				codigo = http.StatusServiceUnavailable
			}
			http.Error(w, "vuelve a probar en un momento", codigo)
		},
	}
}
