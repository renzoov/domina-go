package main

import (
	"fmt"
	"sync"
)

var (
	una   sync.Once
	datos []string
)

func Datos() []string {
	una.Do(func() { datos = []string{"pan", "té"} })
	return datos
}

func main() {
	fmt.Println(Datos(), len(Datos()))
}
