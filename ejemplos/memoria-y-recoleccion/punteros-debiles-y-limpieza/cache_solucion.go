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
	if f := c.m[n].Value(); f != nil {
		return f
	}
	c.Cargas++
	f := &Foto{n}
	c.m[n] = weak.Make(f)
	return f
}

func main() {
	c := &Cache{m: map[string]weak.Pointer[Foto]{}}
	a := c.Leer("playa")
	b := c.Leer("playa")
	fmt.Println(a == b, c.Cargas)
	runtime.KeepAlive(a)
}
