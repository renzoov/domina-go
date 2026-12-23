package main

import "context"

// Fuente es una tienda a la que se le pregunta un precio.
type Fuente func(ctx context.Context) string

// MasRapida pregunta a todas a la vez y se queda con la primera respuesta.
func MasRapida(ctx context.Context, fuentes []Fuente) (string, error) {
	ctx, cancelar := context.WithCancel(ctx)
	defer cancelar() // las que siguen buscando ya pueden parar

	// Con un hueco para cada una, nadie se queda esperando a que lean su respuesta
	respuestas := make(chan string, len(fuentes))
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
