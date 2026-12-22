package main

import (
	"errors"
	"fmt"
	"time"
)

var ErrOrden = errors.New("termina antes de empezar")

func duracion(inicio, fin string) (time.Duration, error) {
	a, err := time.Parse(time.RFC3339, inicio)
	if err != nil {
		return 0, err
	}
	b, err := time.Parse(time.RFC3339, fin)
	if err != nil {
		return 0, err
	}
	if b.Before(a) {
		return 0, ErrOrden
	}
	return b.Sub(a), nil
}

func main() {
	fmt.Println(duracion("2026-06-01T09:00:00-05:00", "2026-06-01T18:30:00+02:00"))
	fmt.Println(duracion("2026-06-01T09:00:00Z", "2026-06-01T08:00:00Z"))
	_, err := duracion("ayer", "hoy")
	fmt.Println(err != nil)
}
