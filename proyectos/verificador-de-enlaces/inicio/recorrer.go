package main

import (
	"context"
	"net/http"
)

// Recorrer visita una web entera desde su inicio, con varios trabajadores a la vez.
// De las páginas de otras webs solo comprueba que respondan. Ninguna dirección se visita dos veces.
func Recorrer(ctx context.Context, cliente *http.Client, inicio string, trabajadores int) ([]Pagina, error) {
	// Paso 3: escribe aquí
	return nil, nil
}

// Informe escribe los enlaces rotos agrupados por la página donde están.
func Informe(paginas []Pagina) string {
	// Paso 4: escribe aquí
	return ""
}
