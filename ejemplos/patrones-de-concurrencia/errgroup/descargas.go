package main

import (
	"context"
	"errors"
	"fmt"

	"golang.org/x/sync/errgroup"
)

func descargar(ctx context.Context, nombre string) error {
	if nombre == "video" {
		return fmt.Errorf("%s: sin red", nombre)
	}
	return ctx.Err()
}

func main() {
	g, ctx := errgroup.WithContext(context.Background())
	for _, n := range []string{"foto", "video", "texto"} {
		g.Go(func() error { return descargar(ctx, n) })
	}
	if err := g.Wait(); errors.Is(err, context.Canceled) || err != nil {
		fmt.Println("algo falló:", err)
	}
}
