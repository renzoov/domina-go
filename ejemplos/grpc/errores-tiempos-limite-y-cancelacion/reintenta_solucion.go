package main

import (
	"context"
	"errors"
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
	var err error
	for i := range 3 {
		if i > 0 {
			select {
			case <-time.After(espera):
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		if err = f(); !errors.Is(err, Caido) {
			return err
		}
	}
	return err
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
