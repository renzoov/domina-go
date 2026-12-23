package main

import (
	"context"
	"net/http"
	"sync"
	"time"
)

// Vigilar pide /salud a cada servidor, ahora y cada cierto tiempo, y apunta si está vivo.
// Está vivo si responde 200 antes de un segundo. Termina cuando se cancela ctx.
func (g *Grupo) Vigilar(ctx context.Context, cada time.Duration) {
	cliente := &http.Client{Timeout: time.Second}
	reloj := time.NewTicker(cada)
	defer reloj.Stop()
	for {
		var wg sync.WaitGroup
		for _, s := range g.servidores {
			wg.Go(func() { // a la vez: uno lento no retrasa a los demás
				peticion, err := http.NewRequestWithContext(ctx, http.MethodGet, s.URL.JoinPath("salud").String(), nil)
				if err != nil {
					return
				}
				respuesta, err := cliente.Do(peticion)
				if err == nil {
					respuesta.Body.Close()
				}
				if ctx.Err() == nil {
					s.Vivo.Store(err == nil && respuesta.StatusCode == http.StatusOK)
				}
			})
		}
		wg.Wait()
		select {
		case <-ctx.Done():
			return
		case <-reloj.C:
		}
	}
}
