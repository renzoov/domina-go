package main

import (
	"context"
	"net/http"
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
	// Paso 2: escribe aquí
	return Pagina{URL: dir}
}
