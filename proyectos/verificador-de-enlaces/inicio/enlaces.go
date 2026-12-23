package main

import (
	"io"
	"net/url"
)

// Enlaces da las direcciones de los <a href> de una página, completas, sin # y sin repetir.
// La base es la dirección de la página: con ella se completan las que van a medias, como «/precios».
func Enlaces(pagina io.Reader, base *url.URL) ([]string, error) {
	// Paso 1: escribe aquí
	return nil, nil
}
