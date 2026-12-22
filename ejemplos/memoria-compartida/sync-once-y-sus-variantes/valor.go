package main

import (
	"fmt"
	"sync"
)

type Config struct{ Idioma string }

var config = sync.OnceValue(func() Config {
	fmt.Println("leyendo configuración…")
	return Config{Idioma: "es"}
})

func main() {
	fmt.Println("arranca")
	fmt.Println(config().Idioma)
	fmt.Println(config().Idioma)
}
