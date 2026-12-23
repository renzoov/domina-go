package main

import (
	"context"
	"io"
	"net/http"
	"strings"
)

// Pagina es lo que pasó al visitar una dirección.
type Pagina struct {
	URL     string
	Desde   string // la página donde estaba el enlace
	Codigo  int    // 200, 404… o 0 si no hubo respuesta
	Err     error
	Enlaces []string
}

func (p Pagina) Rota() bool { return p.Err != nil || p.Codigo >= 400 }

// Visitar pide una dirección. Si responde bien y es HTML, saca también sus enlaces.
func Visitar(ctx context.Context, cliente *http.Client, dir string) Pagina {
	p := Pagina{URL: dir}
	peticion, err := http.NewRequestWithContext(ctx, http.MethodGet, dir, nil)
	if err != nil {
		p.Err = err
		return p
	}
	respuesta, err := cliente.Do(peticion)
	if err != nil {
		p.Err = err
		return p
	}
	defer respuesta.Body.Close()
	p.Codigo = respuesta.StatusCode
	if p.Rota() || !strings.HasPrefix(respuesta.Header.Get("Content-Type"), "text/html") {
		return p
	}
	// Tras una redirección, la base es la dirección final. Más de 5 MB no se leen
	p.Enlaces, p.Err = Enlaces(io.LimitReader(respuesta.Body, 5<<20), respuesta.Request.URL)
	return p
}
