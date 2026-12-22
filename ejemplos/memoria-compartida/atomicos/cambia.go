package main

import (
	"fmt"
	"sync/atomic"
)

type Config struct {
	Idioma string
	Tema   string
}

func main() {
	var actual atomic.Pointer[Config]
	actual.Store(&Config{"es", "claro"})

	vieja := actual.Load()
	actual.Store(&Config{"en", "oscuro"})

	fmt.Println(*vieja, *actual.Load())
}
