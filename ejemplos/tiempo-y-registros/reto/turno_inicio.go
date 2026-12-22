package main

import (
	"errors"
	"fmt"
	"time"
)

var ErrOrden = errors.New("termina antes de empezar")

func duracion(inicio, fin string) (time.Duration, error) {
	return 0, nil
}

func main() {
	fmt.Println(duracion("2026-06-01T09:00:00-05:00", "2026-06-01T18:30:00+02:00"))
	fmt.Println(duracion("2026-06-01T09:00:00Z", "2026-06-01T08:00:00Z"))
	_, err := duracion("ayer", "hoy")
	fmt.Println(err != nil)
}
