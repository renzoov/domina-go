package main

import (
	"fmt"
	"sync"
)

type Config struct{ Idioma, Moneda string }

var actual *Config

func Publicar(c Config) { actual = &c }

func Leer() Config { return *actual }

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
