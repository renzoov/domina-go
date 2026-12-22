package main

import (
	"fmt"
	"testing"
)

type Punto struct{ X, Y int }

//go:noinline
func Nuevo(x, y int) *Punto { return &Punto{x, y} }

//go:noinline
func Valor(x, y int) Punto { return Punto{x, y} }

func main() {
	fmt.Println("puntero:", testing.AllocsPerRun(1000, func() { _ = Nuevo(1, 2) }))
	fmt.Println("valor:  ", testing.AllocsPerRun(1000, func() { _ = Valor(1, 2) }))
}
