package main

import "context"

// Fuente es una tienda a la que se le pregunta un precio.
type Fuente func(ctx context.Context) string

// MasRapida pregunta a todas a la vez y se queda con la primera respuesta.
func MasRapida(ctx context.Context, fuentes []Fuente) (string, error) {
	respuestas := make(chan string)
	for _, f := range fuentes {
		go func() { respuestas <- f(ctx) }()
	}
	select {
	case r := <-respuestas:
		return r, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}
