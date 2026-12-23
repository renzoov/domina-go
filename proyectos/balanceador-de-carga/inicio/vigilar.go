package main

import (
	"context"
	"time"
)

// Vigilar pide /salud a cada servidor, ahora y cada cierto tiempo, y apunta si está vivo.
// Está vivo si responde 200 antes de un segundo. Termina cuando se cancela ctx.
func (g *Grupo) Vigilar(ctx context.Context, cada time.Duration) {
	// Paso 4: escribe aquí
}
