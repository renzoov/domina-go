package main

import "fmt"

// Interfaz: cada figura calcula su área a su manera
type Figura interface{ Area() int }

type Cuadro struct{ L int }
type Rect struct{ A, B int }

func (c Cuadro) Area() int { return c.L * c.L }
func (r Rect) Area() int   { return r.A * r.B }

// Genérico: sirve para cualquier lista, sin mirar qué hay dentro
func Mayor[T any](l []T, medir func(T) int) T {
	m := l[0]
	for _, x := range l {
		if medir(x) > medir(m) {
			m = x
		}
	}
	return m
}

func main() {
	figuras := []Figura{Cuadro{3}, Rect{2, 7}, Cuadro{2}}
	fmt.Println(Mayor(figuras, Figura.Area).Area())
	fmt.Println(Mayor([]string{"sol", "estrella"}, func(s string) int { return len(s) }))
}
