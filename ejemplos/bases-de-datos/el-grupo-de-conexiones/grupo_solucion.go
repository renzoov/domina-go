package main

import (
	"context"
	"fmt"
	"time"
)

type Grupo struct{ libres chan string }

func Nuevo(nombres ...string) *Grupo {
	g := &Grupo{libres: make(chan string, len(nombres))}
	for _, n := range nombres {
		g.libres <- n
	}
	return g
}

func (g *Grupo) Prestar(ctx context.Context) (string, error) {
	select {
	case c := <-g.libres:
		return c, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func (g *Grupo) Devolver(c string) { g.libres <- c }

func main() {
	g := Nuevo("c1")
	ctx, cancelar := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancelar()
	c, err := g.Prestar(ctx)
	fmt.Println(c, err)
	_, err = g.Prestar(ctx)
	fmt.Println(err)
	g.Devolver(c)
	fmt.Println(g.Prestar(context.Background()))
}
