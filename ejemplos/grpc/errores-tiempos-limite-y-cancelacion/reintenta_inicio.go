package main

import (
	"context"
	"fmt"
	"time"
)

type Codigo string

func (c Codigo) Error() string { return string(c) }

const (
	Caido    Codigo = "Unavailable"
	NoExiste Codigo = "NotFound"
)

func Llamar(ctx context.Context, espera time.Duration, f func() error) error {
	return f()
}

func main() {
	prueba := func(errores ...error) {
		n := 0
		err := Llamar(context.Background(), time.Millisecond, func() error { n++; return errores[n-1] })
		fmt.Println(n, err)
	}
	prueba(Caido, Caido, nil)
	prueba(NoExiste, nil)
	prueba(Caido, Caido, Caido, nil)
}
