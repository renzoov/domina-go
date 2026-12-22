package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type Config struct{ Idioma, Moneda string }

var actual atomic.Pointer[Config]

func Publicar(c Config) { actual.Store(&c) }

func Leer() Config { return *actual.Load() }

func main() {
	Publicar(Config{"es", "EUR"})
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() { _ = Leer() })
	}
	Publicar(Config{"en", "USD"})
	wg.Wait()
	fmt.Println(Leer())
}
