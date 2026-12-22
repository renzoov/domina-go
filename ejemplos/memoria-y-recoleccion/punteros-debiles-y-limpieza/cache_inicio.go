package main

import (
	"fmt"
	"runtime"
	"weak"
)

type Foto struct{ Nombre string }

type Cache struct {
	m      map[string]weak.Pointer[Foto]
	Cargas int
}

func (c *Cache) Leer(n string) *Foto {
	c.Cargas++
	return &Foto{n}
}

func main() {
	c := &Cache{m: map[string]weak.Pointer[Foto]{}}
	a := c.Leer("playa")
	b := c.Leer("playa")
	fmt.Println(a == b, c.Cargas)
	runtime.KeepAlive(a)
}
